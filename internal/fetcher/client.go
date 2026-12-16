package fetcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"

	"super-sub/internal/config"
	"super-sub/internal/model"
)

// FetchResult holds the fetched payload and relevant metadata.
type FetchResult struct {
	Body       []byte
	Headers    http.Header
	StatusCode int
	SubInfo    model.SubscriptionInfo
}

// FetchOptions customizes a single Fetch call.
type FetchOptions struct {
	UserAgent string
	NoCache   bool
	TTL       time.Duration
}

// Client fetches remote subscriptions and rulesets safely with SSRF protection,
// singleflight deduplication, size limits, and TTL caching.
type Client struct {
	httpClient      *http.Client
	cache           *Cache[FetchResult]
	sf              singleflight.Group
	maxDownloadSize int64
	defaultUA       string
	cacheEnabled    bool
	defaultTTL      time.Duration
}

// NewClient constructs a Client from FetcherConfig and CacheConfig.
func NewClient(fcfg config.FetcherConfig, ccfg config.CacheConfig) (*Client, error) {
	timeout := fcfg.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	maxSize := fcfg.MaxDownloadSize
	if maxSize <= 0 {
		maxSize = 10 * 1024 * 1024
	}
	defaultUA := fcfg.UserAgent
	if defaultUA == "" {
		defaultUA = "clash.meta/1.18.0"
	}
	defaultTTL := ccfg.SubTTL
	if defaultTTL <= 0 {
		defaultTTL = 60 * time.Second
	}

	var allowAddrs []string
	var proxyFunc func(*http.Request) (*url.URL, error)
	if fcfg.ProxyURL != "" {
		proxyURL, err := url.Parse(fcfg.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid fetcher proxy_url %q: %w", fcfg.ProxyURL, err)
		}
		proxyFunc = http.ProxyURL(proxyURL)
		if proxyURL.Host != "" {
			allowAddrs = append(allowAddrs, proxyURL.Host)
		}
	} else {
		proxyFunc = http.ProxyFromEnvironment
		for _, envKey := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy"} {
			if raw := strings.TrimSpace(os.Getenv(envKey)); raw != "" {
				if u, err := url.Parse(raw); err == nil && u.Host != "" {
					allowAddrs = append(allowAddrs, u.Host)
				}
			}
		}
	}

	transport := &http.Transport{
		Proxy:                 proxyFunc,
		DialContext:           SafeDialContext(fcfg.AllowPrivateIP, timeout, allowAddrs...),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("unsupported redirect scheme %q", req.URL.Scheme)
			}
			return nil
		},
	}

	return &Client{
		httpClient:      httpClient,
		cache:           NewCache[FetchResult](),
		maxDownloadSize: maxSize,
		defaultUA:       defaultUA,
		cacheEnabled:    ccfg.Enabled,
		defaultTTL:      defaultTTL,
	}, nil
}

// Fetch retrieves a remote HTTP/HTTPS URL, using cache and singleflight when enabled.
func (c *Client) Fetch(ctx context.Context, rawURL string, opts FetchOptions) (FetchResult, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return FetchResult{}, fmt.Errorf("invalid url %q: %w", rawURL, err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return FetchResult{}, fmt.Errorf("unsupported url scheme %q", parsed.Scheme)
	}

	ua := opts.UserAgent
	if ua == "" {
		ua = c.defaultUA
	}
	ttl := opts.TTL
	if ttl <= 0 {
		ttl = c.defaultTTL
	}

	cacheKey := ua + "|" + rawURL
	if c.cacheEnabled && !opts.NoCache {
		if res, ok := c.cache.Get(cacheKey); ok {
			return res, nil
		}
	}

	sfKey := cacheKey
	if opts.NoCache {
		sfKey = "nocache|" + cacheKey
	}

	v, err, _ := c.sf.Do(sfKey, func() (any, error) {
		res, fetchErr := c.doFetch(ctx, rawURL, ua)
		if fetchErr != nil {
			return FetchResult{}, fetchErr
		}
		if c.cacheEnabled && !opts.NoCache {
			c.cache.Set(cacheKey, res, ttl)
		}
		return res, nil
	})
	if err != nil {
		return FetchResult{}, err
	}
	return v.(FetchResult), nil
}

func (c *Client) doFetch(ctx context.Context, rawURL, ua string) (FetchResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return FetchResult{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return FetchResult{}, fmt.Errorf("fetch %q: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return FetchResult{}, fmt.Errorf("fetch %q: unexpected status %d", rawURL, resp.StatusCode)
	}

	limited := io.LimitReader(resp.Body, c.maxDownloadSize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return FetchResult{}, fmt.Errorf("read response %q: %w", rawURL, err)
	}
	if int64(len(body)) > c.maxDownloadSize {
		return FetchResult{}, fmt.Errorf("response from %q exceeds max download size (%d bytes)", rawURL, c.maxDownloadSize)
	}

	subInfo := model.ParseSubscriptionUserinfo(resp.Header.Get("Subscription-Userinfo"))

	return FetchResult{
		Body:       body,
		Headers:    resp.Header.Clone(),
		StatusCode: resp.StatusCode,
		SubInfo:    subInfo,
	}, nil
}

// FlushCache clears all cached responses.
func (c *Client) FlushCache() {
	c.cache.Flush()
}
