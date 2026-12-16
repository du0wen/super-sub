package server_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/jsruntime"
	"super-sub/internal/producer"
	"super-sub/internal/profile"
	"super-sub/internal/server"
	"super-sub/internal/service"
	"super-sub/internal/store"
	"super-sub/internal/store/sqlite"
)

func TestStatefulFullFlowAndAuth(t *testing.T) {
	rawSub := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass")) + "@198.51.100.1:8388#HK-Node"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Subscription-Userinfo", "upload=5; download=15; total=500; expire=1900000000")
		_, _ = w.Write([]byte(base64.StdEncoding.EncodeToString([]byte(rawSub))))
	}))
	defer upstream.Close()

	rsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("DOMAIN-SUFFIX,openai.com\n"))
	}))
	defer rsSrv.Close()

	dbPath := filepath.Join(t.TempDir(), "stateful.db")
	st, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	cfg := config.Default()
	cfg.Mode = "full"
	cfg.APIToken = "super-secret"
	cfg.Fetcher.AllowPrivateIP = true
	cfg.Fetcher.Timeout = 5 * time.Second

	fc, err := fetcher.NewClient(cfg.Fetcher, cfg.Cache)
	if err != nil {
		t.Fatal(err)
	}
	reg := producer.NewRegistry()
	profEngine := profile.NewEngine(fc, cfg.Cache.RulesetTTL)
	jsSB := jsruntime.NewSandbox(cfg.JS.Timeout)

	convertSvc := service.NewConvertService(fc, reg, profEngine, profile.NewPongo2Renderer(), jsSB, cfg.Profile)
	statefulSvc := service.NewStatefulService(st, fc, reg, profEngine, jsSB, cfg.Profile)
	router := server.NewRouter(cfg, convertSvc, statefulSvc)

	// 1. Admin API requires X-API-Token
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions", nil)
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
	}

	doAdmin := func(method, path string, payload any) *httptest.ResponseRecorder {
		var body bytes.Buffer
		if payload != nil {
			_ = json.NewEncoder(&body).Encode(payload)
		}
		req := httptest.NewRequest(method, path, &body)
		req.Header.Set("X-API-Token", "super-secret")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 2. Import ACL4SSR INI into Profile
	iniBody := "[custom]\ncustom_proxy_group=MySelect`select`[]DIRECT\nruleset=MySelect," + rsSrv.URL + "\nruleset=MySelect,[]FINAL\n"
	profRec := doAdmin(http.MethodPost, "/api/v1/profiles/import-acl4ssr", map[string]string{
		"name":    "ACL-Test",
		"content": iniBody,
	})
	if profRec.Code != http.StatusCreated {
		t.Fatalf("import-acl4ssr failed: %d %s", profRec.Code, profRec.Body.String())
	}
	var savedProf store.SavedProfile
	_ = json.Unmarshal(profRec.Body.Bytes(), &savedProf)

	// 3. Create Subscription with emoji + Goja JS operator
	subRec := doAdmin(http.MethodPost, "/api/v1/subscriptions", store.Subscription{
		Name:       "MainSub",
		SourceType: "remote",
		URL:        upstream.URL,
		ProfileID:  savedProf.ID,
		Operators: []store.OperatorSpec{
			{Type: "emoji", Config: map[string]any{"add": true}, Enabled: true},
			{
				Type:    "js_operator",
				Script:  `function operator(proxies) { return proxies.map(function(p) { p.name = p.name + " [JS]"; return p; }); }`,
				Enabled: true,
			},
		},
	})
	if subRec.Code != http.StatusCreated {
		t.Fatalf("create sub failed: %d %s", subRec.Code, subRec.Body.String())
	}
	var createdSub store.Subscription
	_ = json.Unmarshal(subRec.Body.Bytes(), &createdSub)

	// 4. Preview Subscription
	prevRec := doAdmin(http.MethodPost, "/api/v1/subscriptions/"+createdSub.ID+"/preview", nil)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("preview failed: %d %s", prevRec.Code, prevRec.Body.String())
	}
	var prevRes service.PreviewResult
	_ = json.Unmarshal(prevRec.Body.Bytes(), &prevRes)
	if prevRes.ProcessedCount != 1 || prevRes.Proxies[0].Name != "🇭🇰 HK-Node [JS]" {
		t.Fatalf("unexpected preview result: %+v", prevRes)
	}

	// 5. Create Share Token via /api/v1/shares and resolve /s/{token}, /s/{token}/nodes, /s/{token}/rules
	tokRec := doAdmin(http.MethodPost, "/api/v1/shares", store.ShareToken{
		Name:          "PhoneShare",
		ResourceType:  "subscription",
		ResourceID:    createdSub.ID,
		DefaultTarget: "mihomo",
	})
	if tokRec.Code != http.StatusCreated {
		t.Fatalf("create share failed: %d %s", tokRec.Code, tokRec.Body.String())
	}
	var createdTok store.ShareToken
	_ = json.Unmarshal(tokRec.Body.Bytes(), &createdTok)

	shareReq := httptest.NewRequest(http.MethodGet, "/s/"+createdTok.Token, nil)
	shareRec := httptest.NewRecorder()
	router.ServeHTTP(shareRec, shareReq)
	if shareRec.Code != http.StatusOK {
		t.Fatalf("share resolve failed: %d %s", shareRec.Code, shareRec.Body.String())
	}
	if !strings.Contains(shareRec.Header().Get("Subscription-Userinfo"), "total=500") {
		t.Fatalf("missing Subscription-Userinfo on share response")
	}
	if !strings.Contains(shareRec.Body.String(), "MySelect") || !strings.Contains(shareRec.Body.String(), "DOMAIN-SUFFIX,openai.com,MySelect") {
		t.Fatalf("expected ACL4SSR groups & rules in share output:\n%s", shareRec.Body.String())
	}

	nodesReq := httptest.NewRequest(http.MethodGet, "/s/"+createdTok.Token+"/nodes", nil)
	nodesRec := httptest.NewRecorder()
	router.ServeHTTP(nodesRec, nodesReq)
	if nodesRec.Code != http.StatusOK || strings.Contains(nodesRec.Body.String(), "proxy-groups:") {
		t.Fatalf("expected nodes-only output on /s/{token}/nodes: %d\n%s", nodesRec.Code, nodesRec.Body.String())
	}

	rulesReq := httptest.NewRequest(http.MethodGet, "/s/"+createdTok.Token+"/rules", nil)
	rulesRec := httptest.NewRecorder()
	router.ServeHTTP(rulesRec, rulesReq)
	if rulesRec.Code != http.StatusOK || !strings.Contains(rulesRec.Body.String(), "DOMAIN-SUFFIX,openai.com,MySelect") {
		t.Fatalf("expected rules output on /s/{token}/rules: %d\n%s", rulesRec.Code, rulesRec.Body.String())
	}

	// 6. Expired token returns 404
	past := time.Now().Add(-time.Hour)
	expRec := doAdmin(http.MethodPost, "/api/v1/shares", store.ShareToken{
		Name:         "Expired",
		ResourceType: "subscription",
		ResourceID:   createdSub.ID,
		ExpiresAt:    &past,
	})
	var expTok store.ShareToken
	_ = json.Unmarshal(expRec.Body.Bytes(), &expTok)

	expShareReq := httptest.NewRequest(http.MethodGet, "/s/"+expTok.Token, nil)
	expShareRec := httptest.NewRecorder()
	router.ServeHTTP(expShareRec, expShareReq)
	if expShareRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for expired token, got %d", expShareRec.Code)
	}
}
