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

	"gopkg.in/yaml.v3"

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
	if cd := shareRec.Header().Get("Content-Disposition"); cd != "attachment; filename*=UTF-8''PhoneShare" {
		t.Fatalf("expected Content-Disposition with PhoneShare, got %q", cd)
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

func TestPreviewCollection(t *testing.T) {
	rawSub := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass")) + "@198.51.100.1:8388#Shared-Node"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Subscription-Userinfo", "upload=10; download=20; total=100; expire=1900000000")
		_, _ = w.Write([]byte(base64.StdEncoding.EncodeToString([]byte(rawSub))))
	}))
	defer upstream.Close()

	dbPath := filepath.Join(t.TempDir(), "collection-preview.db")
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

	sub1Rec := doAdmin(http.MethodPost, "/api/v1/subscriptions", store.Subscription{
		Name:       "RemoteSub",
		SourceType: "remote",
		URL:        upstream.URL,
	})
	if sub1Rec.Code != http.StatusCreated {
		t.Fatalf("create sub1 failed: %d %s", sub1Rec.Code, sub1Rec.Body.String())
	}
	var sub1 store.Subscription
	_ = json.Unmarshal(sub1Rec.Body.Bytes(), &sub1)

	localRaw := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass2")) + "@198.51.100.2:8389#Shared-Node"
	sub2Rec := doAdmin(http.MethodPost, "/api/v1/subscriptions", store.Subscription{
		Name:       "LocalSub",
		SourceType: "local",
		Content:    localRaw,
	})
	if sub2Rec.Code != http.StatusCreated {
		t.Fatalf("create sub2 failed: %d %s", sub2Rec.Code, sub2Rec.Body.String())
	}
	var sub2 store.Subscription
	_ = json.Unmarshal(sub2Rec.Body.Bytes(), &sub2)

	colRec := doAdmin(http.MethodPost, "/api/v1/collections", store.Collection{
		Name:            "Aggregated",
		SubscriptionIDs: []string{sub1.ID, sub2.ID},
		Operators: []store.OperatorSpec{
			{Type: "dedup", Enabled: true},
		},
	})
	if colRec.Code != http.StatusCreated {
		t.Fatalf("create collection failed: %d %s", colRec.Code, colRec.Body.String())
	}
	var col store.Collection
	_ = json.Unmarshal(colRec.Body.Bytes(), &col)

	prevRec := doAdmin(http.MethodPost, "/api/v1/collections/"+col.ID+"/preview", nil)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("preview collection failed: %d %s", prevRec.Code, prevRec.Body.String())
	}
	var prevRes service.PreviewResult
	_ = json.Unmarshal(prevRec.Body.Bytes(), &prevRes)
	if prevRes.RawCount != 2 || prevRes.ProcessedCount != 2 {
		t.Fatalf("expected raw=2 processed=2, got raw=%d processed=%d", prevRes.RawCount, prevRes.ProcessedCount)
	}
	if prevRes.Proxies[0].Source != "RemoteSub" || prevRes.Proxies[1].Source != "LocalSub" {
		t.Fatalf("unexpected proxy sources: %+v", prevRes.Proxies)
	}
	if prevRes.Proxies[0].Name == prevRes.Proxies[1].Name {
		t.Fatalf("expected collection dedup operator to rename duplicate node names, got %q and %q", prevRes.Proxies[0].Name, prevRes.Proxies[1].Name)
	}
	if !prevRes.SubInfo.HasData || prevRes.SubInfo.Total != 100 || prevRes.SubInfo.Download != 20 {
		t.Fatalf("expected merged sub_info from remote subscription, got %+v", prevRes.SubInfo)
	}

	missRec := doAdmin(http.MethodPost, "/api/v1/collections/missing/preview", nil)
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing collection, got %d", missRec.Code)
	}
}

func TestImportProfileSaveRulesetsAndMerge(t *testing.T) {
	rawSub := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass")) + "@198.51.100.1:8388#HK-Node"
	subSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(base64.StdEncoding.EncodeToString([]byte(rawSub))))
	}))
	defer subSrv.Close()

	rsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Github.list":
			_, _ = w.Write([]byte("DOMAIN-SUFFIX,github.com\n"))
		case "/Docker.list":
			_, _ = w.Write([]byte("DOMAIN-SUFFIX,docker.io\n"))
		case "/Developer.list":
			_, _ = w.Write([]byte("DOMAIN-SUFFIX,stackoverflow.com\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rsSrv.Close()

	dbPath := filepath.Join(t.TempDir(), "import-save-rs.db")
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

	iniBody := strings.Join([]string{
		"[custom]",
		"custom_proxy_group=👷 程序员`select`[]DIRECT",
		"ruleset=👷 程序员," + rsSrv.URL + "/Github.list",
		"ruleset=👷 程序员," + rsSrv.URL + "/Docker.list",
		"ruleset=👷 程序员," + rsSrv.URL + "/Developer.list",
		"ruleset=DIRECT,[]FINAL",
	}, "\n")

	impRec := doAdmin(http.MethodPost, "/api/v1/profiles/import", map[string]any{
		"name":          "Dev-Profile-1",
		"format":        "acl4ssr",
		"content":       iniBody,
		"save_rulesets": true,
	})
	if impRec.Code != http.StatusCreated {
		t.Fatalf("import profile failed: %d %s", impRec.Code, impRec.Body.String())
	}
	var prof1 store.SavedProfile
	_ = json.Unmarshal(impRec.Body.Bytes(), &prof1)

	if len(prof1.Profile.Rulesets) != 2 {
		t.Fatalf("expected 2 merged ruleset refs (程序员 + FINAL), got %d: %+v", len(prof1.Profile.Rulesets), prof1.Profile.Rulesets)
	}
	devRef := prof1.Profile.Rulesets[0]
	if devRef.Group != "👷 程序员" || len(devRef.RulesetIDs) != 3 {
		t.Fatalf("expected group 👷 程序员 with 3 ruleset_ids, got %+v", devRef)
	}

	rsListRec := doAdmin(http.MethodGet, "/api/v1/rulesets", nil)
	var savedRS []store.SavedRuleset
	_ = json.Unmarshal(rsListRec.Body.Bytes(), &savedRS)
	if len(savedRS) != 3 {
		t.Fatalf("expected 3 saved rulesets in library, got %d", len(savedRS))
	}

	// Second import with same URLs must reuse existing ruleset records
	impRec2 := doAdmin(http.MethodPost, "/api/v1/profiles/import", map[string]any{
		"name":          "Dev-Profile-2",
		"format":        "acl4ssr",
		"content":       iniBody,
		"save_rulesets": true,
	})
	if impRec2.Code != http.StatusCreated {
		t.Fatalf("second import failed: %d %s", impRec2.Code, impRec2.Body.String())
	}
	var prof2 store.SavedProfile
	_ = json.Unmarshal(impRec2.Body.Bytes(), &prof2)

	rsListRec2 := doAdmin(http.MethodGet, "/api/v1/rulesets", nil)
	var savedRS2 []store.SavedRuleset
	_ = json.Unmarshal(rsListRec2.Body.Bytes(), &savedRS2)
	if len(savedRS2) != 3 {
		t.Fatalf("expected deduplicated ruleset count 3, got %d", len(savedRS2))
	}
	for i := range devRef.RulesetIDs {
		if prof2.Profile.Rulesets[0].RulesetIDs[i] != devRef.RulesetIDs[i] {
			t.Fatalf("expected reused ruleset IDs, got %v vs %v", prof2.Profile.Rulesets[0].RulesetIDs, devRef.RulesetIDs)
		}
	}

	// Create subscription + share token and resolve config
	subRec := doAdmin(http.MethodPost, "/api/v1/subscriptions", store.Subscription{
		Name:       "TestSub",
		SourceType: "remote",
		URL:        subSrv.URL,
	})
	var sub store.Subscription
	_ = json.Unmarshal(subRec.Body.Bytes(), &sub)

	tokRec := doAdmin(http.MethodPost, "/api/v1/shares", store.ShareToken{
		Name:          "DevShare",
		ResourceType:  "subscription",
		ResourceID:    sub.ID,
		ProfileID:     prof1.ID,
		DefaultTarget: "mihomo",
	})
	var tok store.ShareToken
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tok)

	shareReq := httptest.NewRequest(http.MethodGet, "/s/"+tok.Token, nil)
	shareRec := httptest.NewRecorder()
	router.ServeHTTP(shareRec, shareReq)
	if shareRec.Code != http.StatusOK {
		t.Fatalf("share resolve failed: %d %s", shareRec.Code, shareRec.Body.String())
	}
	var parsed struct {
		Rules []string `yaml:"rules"`
	}
	if err := yaml.Unmarshal(shareRec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal mihomo yaml: %v", err)
	}
	joinedRules := strings.Join(parsed.Rules, "\n")
	for _, want := range []string{
		"DOMAIN-SUFFIX,github.com,👷 程序员",
		"DOMAIN-SUFFIX,docker.io,👷 程序员",
		"DOMAIN-SUFFIX,stackoverflow.com,👷 程序员",
	} {
		if !strings.Contains(joinedRules, want) {
			t.Fatalf("expected %q in resolved rules:\n%s", want, joinedRules)
		}
	}
}

func TestPreviewProfile(t *testing.T) {
	subSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ss://YWVzLTEyOC1nY206cGFzcw@198.51.100.10:8388#HK-Real-01\n"))
	}))
	defer subSrv.Close()

	dbPath := filepath.Join(t.TempDir(), "profile-preview.db")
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

	subRec := doAdmin(http.MethodPost, "/api/v1/subscriptions", store.Subscription{
		Name:       "RealSub",
		SourceType: "remote",
		URL:        subSrv.URL,
	})
	var sub store.Subscription
	_ = json.Unmarshal(subRec.Body.Bytes(), &sub)

	sampleProf := map[string]any{
		"name": "PreviewDraft",
		"groups": []map[string]any{
			{"name": "Proxy", "type": "select", "proxies": []string{"HK", "DIRECT"}},
			{"name": "HK", "type": "url-test", "filter": "香港|HK", "url": "http://www.gstatic.com/generate_204", "interval": 300},
		},
		"rulesets": []map[string]any{
			{"group": "DIRECT", "source": "GEOIP,CN", "format": "inline"},
			{"group": "Proxy", "source": "MATCH", "format": "inline"},
		},
		"base_templates": map[string]string{
			"quanx": "[general]\nserver_check_url=http://www.gstatic.com/generate_204\n\n[dns]\nserver=223.5.5.5",
		},
	}

	// 1. Built-in sample nodes -> quanx
	rec1 := doAdmin(http.MethodPost, "/api/v1/profiles/preview", map[string]any{
		"profile": sampleProf,
		"target":  "quanx",
	})
	if rec1.Code != http.StatusOK {
		t.Fatalf("preview with sample nodes failed: %d %s", rec1.Code, rec1.Body.String())
	}
	var res1 service.ProfilePreviewResult
	_ = json.Unmarshal(rec1.Body.Bytes(), &res1)
	if res1.ProxyCount != 5 || res1.GroupCount != 2 || !strings.Contains(res1.Content, "[server_local]") || !strings.Contains(res1.Content, "[policy]") {
		t.Fatalf("unexpected sample preview result: %+v", res1)
	}

	// 2. Real subscription -> mihomo
	rec2 := doAdmin(http.MethodPost, "/api/v1/profiles/preview", map[string]any{
		"profile":       sampleProf,
		"target":        "mihomo",
		"resource_type": "subscription",
		"resource_id":   sub.ID,
	})
	if rec2.Code != http.StatusOK {
		t.Fatalf("preview with real subscription failed: %d %s", rec2.Code, rec2.Body.String())
	}
	var res2 service.ProfilePreviewResult
	_ = json.Unmarshal(rec2.Body.Bytes(), &res2)
	if res2.ProxyCount != 1 || !strings.Contains(res2.Content, "HK-Real-01") {
		t.Fatalf("unexpected subscription preview result: %+v", res2)
	}
}
