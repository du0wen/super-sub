package server_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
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
)

func TestStatelessSubEndToEnd(t *testing.T) {
	// Mock upstream subscription returning base64-encoded URIs + Subscription-Userinfo
	rawSub := strings.Join([]string{
		"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass")) + "@198.51.100.1:8388#HK-Node",
		"vless://11111111-1111-1111-1111-111111111111@198.51.100.2:443?security=tls&sni=jp.example.com#JP-Node",
		"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:pass")) + "@198.51.100.3:8388#剩余流量：10GB",
	}, "\n")
	encodedSub := base64.StdEncoding.EncodeToString([]byte(rawSub))

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Subscription-Userinfo", "upload=10; download=20; total=100; expire=1900000000")
		_, _ = w.Write([]byte(encodedSub))
	}))
	defer upstream.Close()

	cfg := config.Default()
	cfg.Fetcher.AllowPrivateIP = true
	cfg.Fetcher.Timeout = 5 * time.Second

	fc, err := fetcher.NewClient(cfg.Fetcher, cfg.Cache)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewConvertService(
		fc,
		producer.NewRegistry(),
		profile.NewEngine(fc, cfg.Cache.RulesetTTL),
		profile.NewPongo2Renderer(),
		jsruntime.NewSandbox(cfg.JS.Timeout),
		cfg.Profile,
	)
	router := server.NewRouter(cfg, svc, nil)

	t.Run("convert/config to mihomo with emoji and useless filter", func(t *testing.T) {
		reqURL := "/convert/config?target=mihomo&useless=true&emoji=true&url=" + url.QueryEscape(upstream.URL)
		req := httptest.NewRequest(http.MethodGet, reqURL, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Subscription-Userinfo"); !strings.Contains(got, "total=100") {
			t.Fatalf("missing Subscription-Userinfo header, got %q", got)
		}
		if got := rec.Header().Get("X-Proxy-Count"); got != "2" {
			t.Fatalf("expected X-Proxy-Count=2, got %q", got)
		}
		var doc struct {
			Proxies []struct {
				Name string `yaml:"name"`
			} `yaml:"proxies"`
			ProxyGroups []any `yaml:"proxy-groups"`
		}
		if err := yaml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("invalid mihomo yaml: %v", err)
		}
		if len(doc.Proxies) != 2 || doc.Proxies[0].Name != "🇭🇰 HK-Node" || doc.Proxies[1].Name != "🇯🇵 JP-Node" {
			t.Fatalf("unexpected decoded proxies: %+v", doc.Proxies)
		}
		if len(doc.ProxyGroups) == 0 {
			t.Fatalf("expected proxy-groups in /convert/config output")
		}
	})

	t.Run("convert/nodes returns proxies only", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/convert/nodes?target=mihomo&useless=true&url="+url.QueryEscape(upstream.URL), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if _, hasGroups := doc["proxy-groups"]; hasGroups {
			t.Fatalf("expected no proxy-groups in /convert/nodes output")
		}
	})

	t.Run("legacy /sub is removed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/sub?target=mihomo&url="+url.QueryEscape(upstream.URL), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for removed /sub, got %d", rec.Code)
		}
	})

	t.Run("target=auto via User-Agent", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/convert/config?target=auto&url="+url.QueryEscape(upstream.URL), nil)
		req.Header.Set("User-Agent", "sing-box 1.9.0")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"outbounds"`) {
			t.Fatalf("expected singbox json output, got:\n%s", rec.Body.String())
		}
	})

	t.Run("version, healthz, and cache flush", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("healthz status=%d", rec.Code)
		}

		flushReq := httptest.NewRequest(http.MethodPost, "/api/v1/cache/flush", nil)
		flushRec := httptest.NewRecorder()
		router.ServeHTTP(flushRec, flushReq)
		if flushRec.Code != http.StatusOK {
			t.Fatalf("cache flush status=%d", flushRec.Code)
		}
	})

	t.Run("convert/config with ACL4SSR, convert/rules, and convert/template", func(t *testing.T) {
		rsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("DOMAIN-SUFFIX,example.com\n"))
		}))
		defer rsSrv.Close()

		iniSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("[custom]\ncustom_proxy_group=MyProxy`select`[]DIRECT\nruleset=MyProxy," + rsSrv.URL + "\nruleset=MyProxy,[]FINAL\n"))
		}))
		defer iniSrv.Close()

		reqURL := "/convert/config?target=mihomo&url=" + url.QueryEscape(upstream.URL) + "&config=" + url.QueryEscape(iniSrv.URL)
		req := httptest.NewRequest(http.MethodGet, reqURL, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("convert/config with ACL4SSR failed: %d %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "MyProxy") || !strings.Contains(rec.Body.String(), "DOMAIN-SUFFIX,example.com,MyProxy") {
			t.Fatalf("unexpected mihomo config with ACL4SSR:\n%s", rec.Body.String())
		}

		rsReq := httptest.NewRequest(http.MethodGet, "/convert/rules?target=quanx&group=DIRECT&url="+url.QueryEscape(rsSrv.URL), nil)
		rsRec := httptest.NewRecorder()
		router.ServeHTTP(rsRec, rsReq)
		if rsRec.Code != http.StatusOK || !strings.Contains(rsRec.Body.String(), "HOST-SUFFIX,example.com,DIRECT") {
			t.Fatalf("convert/rules failed: %d %s", rsRec.Code, rsRec.Body.String())
		}

		renderReq := httptest.NewRequest(http.MethodPost, "/convert/template", strings.NewReader(`{"template":"port={{ port }}","vars":{"port":7890}}`))
		renderRec := httptest.NewRecorder()
		router.ServeHTTP(renderRec, renderReq)
		if renderRec.Code != http.StatusOK || renderRec.Body.String() != "port=7890" {
			t.Fatalf("convert/template failed: %d %s", renderRec.Code, renderRec.Body.String())
		}
	})

	t.Run("upstream UA replaces curl with default clash.meta UA", func(t *testing.T) {
		var seenUA string
		uaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seenUA = r.UserAgent()
			_, _ = w.Write([]byte(encodedSub))
		}))
		defer uaSrv.Close()

		req := httptest.NewRequest(http.MethodGet, "/convert/config?target=mihomo&nocache=true&url="+url.QueryEscape(uaSrv.URL), nil)
		req.Header.Set("User-Agent", "curl/8.7.1")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || seenUA != "clash.meta/1.18.0" {
			t.Fatalf("expected clash.meta/1.18.0 upstream UA, got %q (status=%d)", seenUA, rec.Code)
		}

		req2 := httptest.NewRequest(http.MethodGet, "/convert/config?target=mihomo&nocache=true&ua=CustomClient/1.0&url="+url.QueryEscape(uaSrv.URL), nil)
		rec2 := httptest.NewRecorder()
		router.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK || seenUA != "CustomClient/1.0" {
			t.Fatalf("expected CustomClient/1.0 upstream UA, got %q", seenUA)
		}
	})
}
