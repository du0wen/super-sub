package uri

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"super-sub/internal/model"
)

func parseSS(raw string) (model.Proxy, error) {
	body, name := splitFragment(raw)
	body = strings.TrimPrefix(body, "ss://")

	var query url.Values
	if qIdx := strings.Index(body, "?"); qIdx != -1 {
		var err error
		query, err = url.ParseQuery(body[qIdx+1:])
		if err != nil {
			query = url.Values{}
		}
		body = body[:qIdx]
	}

	var cipher, password, server string
	var port int

	if atIdx := strings.LastIndex(body, "@"); atIdx != -1 {
		// SIP002: base64(method:password)@host:port or method:password@host:port
		userInfo := body[:atIdx]
		hostPort := body[atIdx+1:]

		if strings.Contains(userInfo, ":") {
			parts := strings.SplitN(userInfo, ":", 2)
			cipher, _ = url.PathUnescape(parts[0])
			password, _ = url.PathUnescape(parts[1])
		} else {
			decoded, err := DecodeBase64Flexible(userInfo)
			if err != nil {
				return model.Proxy{}, fmt.Errorf("ss decode userinfo: %w", err)
			}
			parts := strings.SplitN(string(decoded), ":", 2)
			if len(parts) != 2 {
				return model.Proxy{}, fmt.Errorf("ss invalid userinfo format")
			}
			cipher = parts[0]
			password = parts[1]
		}

		h, pStr, err := net.SplitHostPort(hostPort)
		if err != nil {
			return model.Proxy{}, fmt.Errorf("ss invalid host:port %q: %w", hostPort, err)
		}
		p, err := parsePort(pStr)
		if err != nil {
			return model.Proxy{}, fmt.Errorf("ss %w", err)
		}
		server = h
		port = p
	} else {
		// Legacy: ss://base64(method:password@host:port)
		decoded, err := DecodeBase64Flexible(body)
		if err != nil {
			return model.Proxy{}, fmt.Errorf("ss decode legacy: %w", err)
		}
		s := string(decoded)
		idx := strings.LastIndex(s, "@")
		if idx == -1 {
			return model.Proxy{}, fmt.Errorf("ss legacy missing '@'")
		}
		cred := strings.SplitN(s[:idx], ":", 2)
		if len(cred) != 2 {
			return model.Proxy{}, fmt.Errorf("ss legacy invalid credentials")
		}
		cipher = cred[0]
		password = cred[1]
		h, pStr, err := net.SplitHostPort(s[idx+1:])
		if err != nil {
			return model.Proxy{}, fmt.Errorf("ss legacy invalid host:port: %w", err)
		}
		p, err := parsePort(pStr)
		if err != nil {
			return model.Proxy{}, fmt.Errorf("ss legacy %w", err)
		}
		server = h
		port = p
	}

	proxy := model.Proxy{
		Name:     defaultName(name, server, port),
		Type:     model.TypeSS,
		Server:   server,
		Port:     port,
		Cipher:   cipher,
		Password: password,
	}

	if query != nil {
		if udp := parseBoolParam(query.Get("udp")); udp != model.TriUnset {
			proxy.UDP = udp
		}
		if tfo := parseBoolParam(query.Get("tfo")); tfo != model.TriUnset {
			proxy.TFO = tfo
		}
		if pluginRaw := query.Get("plugin"); pluginRaw != "" {
			pluginName, pluginOpts := parseSSPlugin(pluginRaw)
			proxy.SS = &model.SSOptions{
				Plugin:     pluginName,
				PluginOpts: pluginOpts,
			}
		}
	}

	return proxy, nil
}

func parseSSPlugin(raw string) (string, map[string]any) {
	parts := strings.Split(raw, ";")
	name := strings.TrimSpace(parts[0])
	if name == "simple-obfs" || name == "obfs-local" {
		name = "obfs"
	}
	opts := make(map[string]any)
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if kv := strings.SplitN(p, "=", 2); len(kv) == 2 {
			k := strings.TrimSpace(kv[0])
			v := strings.TrimSpace(kv[1])
			switch k {
			case "obfs":
				opts["mode"] = v
			case "obfs-host":
				opts["host"] = v
			default:
				opts[k] = v
			}
		} else {
			opts[p] = true
		}
	}
	if len(opts) == 0 {
		opts = nil
	}
	return name, opts
}
