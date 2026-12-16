package model

import "maps"

// ProxyType represents the normalized proxy protocol identifier.
type ProxyType string

const (
	TypeSS        ProxyType = "ss"
	TypeSSR       ProxyType = "ssr"
	TypeVMess     ProxyType = "vmess"
	TypeVLESS     ProxyType = "vless"
	TypeTrojan    ProxyType = "trojan"
	TypeTUIC      ProxyType = "tuic"
	TypeHysteria  ProxyType = "hysteria"
	TypeHysteria2 ProxyType = "hysteria2"
	TypeWireGuard ProxyType = "wireguard"
	TypeSnell     ProxyType = "snell"
	TypeAnyTLS    ProxyType = "anytls"
	TypeMieru     ProxyType = "mieru"
	TypeSOCKS5    ProxyType = "socks5"
	TypeHTTP      ProxyType = "http"
	TypeHTTPS     ProxyType = "https"
)

// TriBool represents an optional boolean (unset, true, false).
type TriBool uint8

const (
	TriUnset TriBool = iota
	TriTrue
	TriFalse
)

// FromBool converts a bool into a TriBool.
func FromBool(v bool) TriBool {
	if v {
		return TriTrue
	}
	return TriFalse
}

// Ptr returns a *bool for set values, or nil when TriUnset.
func (t TriBool) Ptr() *bool {
	switch t {
	case TriTrue:
		v := true
		return &v
	case TriFalse:
		v := false
		return &v
	default:
		return nil
	}
}

// TransportConfig holds normalized transport layer settings.
type TransportConfig struct {
	Type                string            `json:"type,omitempty"` // tcp, ws, grpc, h2, http, httpupgrade, xhttp, quic
	Path                string            `json:"path,omitempty"`
	Host                string            `json:"host,omitempty"`
	Headers             map[string]string `json:"headers,omitempty"`
	ServiceName         string            `json:"service_name,omitempty"`
	Mode                string            `json:"mode,omitempty"`
	MaxEarlyData        int               `json:"max_early_data,omitempty"`
	EarlyDataHeaderName string            `json:"early_data_header_name,omitempty"`
}

// RealityConfig holds Reality TLS settings.
type RealityConfig struct {
	PublicKey string `json:"public_key,omitempty"`
	ShortID   string `json:"short_id,omitempty"`
}

// TLSConfig holds normalized TLS settings.
type TLSConfig struct {
	Enabled           bool           `json:"enabled,omitempty"`
	SNI               string         `json:"sni,omitempty"`
	ALPN              []string       `json:"alpn,omitempty"`
	SkipCertVerify    TriBool        `json:"skip_cert_verify,omitempty"`
	Fingerprint       string         `json:"fingerprint,omitempty"`
	ClientFingerprint string         `json:"client_fingerprint,omitempty"`
	Reality           *RealityConfig `json:"reality,omitempty"`
	TLS13             TriBool        `json:"tls13,omitempty"`
}

// SSOptions holds Shadowsocks-specific options.
type SSOptions struct {
	Plugin     string         `json:"plugin,omitempty"`
	PluginOpts map[string]any `json:"plugin_opts,omitempty"`
	UDPOverTCP TriBool        `json:"udp_over_tcp,omitempty"`
}

// SSROptions holds ShadowsocksR-specific options.
type SSROptions struct {
	Protocol      string `json:"protocol,omitempty"`
	ProtocolParam string `json:"protocol_param,omitempty"`
	Obfs          string `json:"obfs,omitempty"`
	ObfsParam     string `json:"obfs_param,omitempty"`
}

// VMessOptions holds VMess-specific options.
type VMessOptions struct {
	AlterID int  `json:"alter_id,omitempty"`
	AEAD    bool `json:"aead,omitempty"`
	Packet  string `json:"packet_encoding,omitempty"`
}

// VLESSOptions holds VLESS-specific options.
type VLESSOptions struct {
	Flow           string `json:"flow,omitempty"`
	Encryption     string `json:"encryption,omitempty"`
	PacketEncoding string `json:"packet_encoding,omitempty"`
}

// Hysteria2Options holds Hysteria2-specific options.
type Hysteria2Options struct {
	Obfs         string `json:"obfs,omitempty"`
	ObfsPassword string `json:"obfs_password,omitempty"`
	Ports        string `json:"ports,omitempty"`
	Up           string `json:"up,omitempty"`
	Down         string `json:"down,omitempty"`
	HopInterval  int    `json:"hop_interval,omitempty"`
}

// TUICOptions holds TUIC-specific options.
type TUICOptions struct {
	CongestionController string `json:"congestion_controller,omitempty"`
	UDPRelayMode         string `json:"udp_relay_mode,omitempty"`
	DisableSNI           bool   `json:"disable_sni,omitempty"`
	ReduceRTT            bool   `json:"reduce_rtt,omitempty"`
	HeartbeatInterval    int    `json:"heartbeat_interval,omitempty"`
}

// WireGuardOptions holds WireGuard-specific options.
type WireGuardOptions struct {
	PrivateKey   string   `json:"private_key,omitempty"`
	PublicKey    string   `json:"public_key,omitempty"`
	PreSharedKey string   `json:"pre_shared_key,omitempty"`
	IP           string   `json:"ip,omitempty"`
	IPv6         string   `json:"ipv6,omitempty"`
	Reserved     []uint8  `json:"reserved,omitempty"`
	MTU          int      `json:"mtu,omitempty"`
	DNS          []string `json:"dns,omitempty"`
	KeepAlive    int      `json:"keep_alive,omitempty"`
}

// SnellOptions holds Snell-specific options.
type SnellOptions struct {
	Version  int    `json:"version,omitempty"`
	Obfs     string `json:"obfs,omitempty"`
	ObfsHost string `json:"obfs_host,omitempty"`
	PSK      string `json:"psk,omitempty"`
}

// AnyTLSOptions holds AnyTLS-specific options.
type AnyTLSOptions struct {
	IdleSessionCheckInterval int `json:"idle_session_check_interval,omitempty"`
	IdleSessionTimeout       int `json:"idle_session_timeout,omitempty"`
	MinIdleSession           int `json:"min_idle_session,omitempty"`
}

// Proxy is the canonical intermediate representation (IR) for a proxy node.
type Proxy struct {
	Name            string           `json:"name"`
	Type            ProxyType        `json:"type"`
	Server          string           `json:"server"`
	Port            int              `json:"port"`
	Password        string           `json:"password,omitempty"`
	Username        string           `json:"username,omitempty"`
	UUID            string           `json:"uuid,omitempty"`
	Cipher          string           `json:"cipher,omitempty"`
	UDP             TriBool          `json:"udp,omitempty"`
	TFO             TriBool          `json:"tfo,omitempty"`
	TLS             *TLSConfig       `json:"tls,omitempty"`
	Transport       *TransportConfig `json:"transport,omitempty"`
	UnderlyingProxy string           `json:"underlying_proxy,omitempty"`
	Source          string           `json:"source,omitempty"`

	SS        *SSOptions        `json:"ss,omitempty"`
	SSR       *SSROptions       `json:"ssr,omitempty"`
	VMess     *VMessOptions     `json:"vmess,omitempty"`
	VLESS     *VLESSOptions     `json:"vless,omitempty"`
	Hysteria2 *Hysteria2Options `json:"hysteria2,omitempty"`
	TUIC      *TUICOptions      `json:"tuic,omitempty"`
	WireGuard *WireGuardOptions `json:"wireguard,omitempty"`
	Snell     *SnellOptions     `json:"snell,omitempty"`
	AnyTLS    *AnyTLSOptions    `json:"anytls,omitempty"`

	Extra map[string]any `json:"extra,omitempty"`
}

// Clone returns a deep copy of the Proxy so pipeline operators can mutate safely.
func (p Proxy) Clone() Proxy {
	out := p
	if p.TLS != nil {
		t := *p.TLS
		if p.TLS.ALPN != nil {
			t.ALPN = append([]string(nil), p.TLS.ALPN...)
		}
		if p.TLS.Reality != nil {
			r := *p.TLS.Reality
			t.Reality = &r
		}
		out.TLS = &t
	}
	if p.Transport != nil {
		tr := *p.Transport
		if p.Transport.Headers != nil {
			tr.Headers = maps.Clone(p.Transport.Headers)
		}
		out.Transport = &tr
	}
	if p.SS != nil {
		v := *p.SS
		if p.SS.PluginOpts != nil {
			v.PluginOpts = maps.Clone(p.SS.PluginOpts)
		}
		out.SS = &v
	}
	if p.SSR != nil {
		v := *p.SSR
		out.SSR = &v
	}
	if p.VMess != nil {
		v := *p.VMess
		out.VMess = &v
	}
	if p.VLESS != nil {
		v := *p.VLESS
		out.VLESS = &v
	}
	if p.Hysteria2 != nil {
		v := *p.Hysteria2
		out.Hysteria2 = &v
	}
	if p.TUIC != nil {
		v := *p.TUIC
		out.TUIC = &v
	}
	if p.WireGuard != nil {
		v := *p.WireGuard
		if p.WireGuard.Reserved != nil {
			v.Reserved = append([]uint8(nil), p.WireGuard.Reserved...)
		}
		if p.WireGuard.DNS != nil {
			v.DNS = append([]string(nil), p.WireGuard.DNS...)
		}
		out.WireGuard = &v
	}
	if p.Snell != nil {
		v := *p.Snell
		out.Snell = &v
	}
	if p.AnyTLS != nil {
		v := *p.AnyTLS
		out.AnyTLS = &v
	}
	if p.Extra != nil {
		out.Extra = maps.Clone(p.Extra)
	}
	return out
}
