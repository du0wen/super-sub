package fetcher_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
)

func TestIsPrivateOrReservedIP(t *testing.T) {
	if !fetcher.IsPrivateOrReservedIP(net.ParseIP("127.0.0.1")) {
		t.Fatalf("expected 127.0.0.1 to be blocked")
	}
	if !fetcher.IsPrivateOrReservedIP(net.ParseIP("10.0.0.1")) {
		t.Fatalf("expected 10.0.0.1 to be blocked")
	}
	if !fetcher.IsPrivateOrReservedIP(net.ParseIP("169.254.169.254")) {
		t.Fatalf("expected 169.254.169.254 to be blocked")
	}
	if fetcher.IsPrivateOrReservedIP(net.ParseIP("198.18.0.1")) {
		t.Fatalf("expected 198.18.0.1 (Fake-IP) to be allowed")
	}
	if fetcher.IsPrivateOrReservedIP(net.ParseIP("fdfe:dcba:9876::5b")) {
		t.Fatalf("expected fdfe:dcba:9876::5b (IPv6 Fake-IP) to be allowed")
	}
	if fetcher.IsPrivateOrReservedIP(net.ParseIP("fc00::1")) {
		t.Fatalf("expected fc00::1 (IPv6 Fake-IP) to be allowed")
	}
	if !fetcher.IsPrivateOrReservedIP(net.ParseIP("::1")) {
		t.Fatalf("expected ::1 to be blocked")
	}
	if !fetcher.IsPrivateOrReservedIP(net.ParseIP("fd12:3456:789a::1")) {
		t.Fatalf("expected non-Fake-IP ULA fd12:3456:789a::1 to be blocked")
	}
	if fetcher.IsPrivateOrReservedIP(net.ParseIP("1.1.1.1")) {
		t.Fatalf("expected 1.1.1.1 to be allowed")
	}
}

func TestSSRFBlockedByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("should not reach"))
	}))
	defer srv.Close()

	client, err := fetcher.NewClient(config.FetcherConfig{
		Timeout:        5 * time.Second,
		AllowPrivateIP: false,
	}, config.CacheConfig{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Fetch(context.Background(), srv.URL, fetcher.FetchOptions{})
	if err == nil || !strings.Contains(err.Error(), "ssrf blocked") {
		t.Fatalf("expected ssrf blocked error, got: %v", err)
	}
}

func TestCacheAndUserinfo(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Subscription-Userinfo", "upload=100; download=200; total=1000; expire=1800000000")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client, err := fetcher.NewClient(config.FetcherConfig{
		Timeout:        5 * time.Second,
		AllowPrivateIP: true,
	}, config.CacheConfig{
		Enabled: true,
		SubTTL:  30 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	res1, err := client.Fetch(context.Background(), srv.URL, fetcher.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	res2, err := client.Fetch(context.Background(), srv.URL, fetcher.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 upstream hit due to cache, got %d", hits.Load())
	}
	if !res1.SubInfo.HasData || res2.SubInfo.Total != 1000 {
		t.Fatalf("unexpected subinfo: %+v", res2.SubInfo)
	}
}
