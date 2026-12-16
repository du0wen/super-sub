package uri

import (
	"fmt"
	"net/url"
	"strings"

	"super-sub/internal/model"
)

func parseSSR(raw string) (model.Proxy, error) {
	payload := strings.TrimPrefix(raw, "ssr://")
	decoded, err := DecodeBase64Flexible(payload)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("ssr decode: %w", err)
	}
	s := string(decoded)

	mainPart := s
	var query url.Values
	if idx := strings.Index(s, "/?"); idx != -1 {
		mainPart = s[:idx]
		query, _ = url.ParseQuery(s[idx+2:])
	} else if idx := strings.Index(s, "?"); idx != -1 {
		mainPart = s[:idx]
		query, _ = url.ParseQuery(s[idx+1:])
	}

	// Format: server:port:protocol:method:obfs:base64pass
	parts := strings.Split(mainPart, ":")
	if len(parts) < 6 {
		return model.Proxy{}, fmt.Errorf("ssr invalid payload fields")
	}
	// Handle IPv6 server if colons exist before port
	n := len(parts)
	b64Pass := parts[n-1]
	obfs := parts[n-2]
	method := parts[n-3]
	protocol := parts[n-4]
	portStr := parts[n-5]
	server := strings.Trim(strings.Join(parts[:n-5], ":"), "[]")

	port, err := parsePort(portStr)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("ssr %w", err)
	}
	passBytes, err := DecodeBase64Flexible(b64Pass)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("ssr decode password: %w", err)
	}

	var name, obfsParam, protoParam string
	if query != nil {
		if r := query.Get("remarks"); r != "" {
			if b, err := DecodeBase64Flexible(r); err == nil {
				name = string(b)
			}
		}
		if op := query.Get("obfsparam"); op != "" {
			if b, err := DecodeBase64Flexible(op); err == nil {
				obfsParam = string(b)
			}
		}
		if pp := query.Get("protoparam"); pp != "" {
			if b, err := DecodeBase64Flexible(pp); err == nil {
				protoParam = string(b)
			}
		}
	}

	return model.Proxy{
		Name:     defaultName(name, server, port),
		Type:     model.TypeSSR,
		Server:   server,
		Port:     port,
		Cipher:   method,
		Password: string(passBytes),
		SSR: &model.SSROptions{
			Protocol:      protocol,
			ProtocolParam: protoParam,
			Obfs:          obfs,
			ObfsParam:     obfsParam,
		},
	}, nil
}
