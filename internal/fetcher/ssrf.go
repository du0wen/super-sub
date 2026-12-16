package fetcher

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"
)

var fakeIPPrefixes = []netip.Prefix{
	netip.MustParsePrefix("198.18.0.0/15"),       // IPv4 Fake-IP (Clash / Mihomo / Surge / Sing-box)
	netip.MustParsePrefix("fdfe:dcba:9876::/48"), // IPv6 Fake-IP (sing-box / Mihomo default)
	netip.MustParsePrefix("fc00::/18"),           // IPv6 Fake-IP (Clash / Mihomo)
}

var extraBlockedCIDRs = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),   // CGNAT (RFC 6598)
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF Protocol Assignments
	netip.MustParsePrefix("240.0.0.0/4"),     // Reserved
	netip.MustParsePrefix("255.255.255.255/32"),
}

// IsPrivateOrReservedIP reports whether ip is loopback, private, link-local,
// multicast, unspecified, or in another reserved range.
// Proxy TUN Fake-IP ranges are explicitly allowed.
func IsPrivateOrReservedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	for _, prefix := range fakeIPPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() ||
		ip.IsInterfaceLocalMulticast() {
		return true
	}
	for _, prefix := range extraBlockedCIDRs {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// SafeDialContext returns a DialContext function that blocks connections to
// private or reserved IPs when allowPrivate is false.
// Explicitly configured upstream proxy addresses in allowAddrs are permitted.
func SafeDialContext(allowPrivate bool, timeout time.Duration, allowAddrs ...string) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}
	if allowPrivate {
		return dialer.DialContext
	}

	allowed := make(map[string]bool, len(allowAddrs))
	for _, a := range allowAddrs {
		if a != "" {
			allowed[a] = true
		}
	}

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if allowed[addr] {
			return dialer.DialContext(ctx, network, addr)
		}
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("invalid address %q: %w", addr, err)
		}

		// If host is already an IP literal, validate immediately.
		if ip := net.ParseIP(host); ip != nil {
			if IsPrivateOrReservedIP(ip) {
				return nil, fmt.Errorf("ssrf blocked: private or reserved ip %s", ip.String())
			}
			return dialer.DialContext(ctx, network, addr)
		}

		ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", host, err)
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("no ip addresses resolved for %q", host)
		}

		var safeIP net.IP
		for _, ip := range ips {
			if IsPrivateOrReservedIP(ip) {
				return nil, fmt.Errorf("ssrf blocked: %q resolved to private or reserved ip %s", host, ip.String())
			}
			if safeIP == nil {
				safeIP = ip
			}
		}

		// Dial the validated IP directly to prevent DNS rebinding.
		target := net.JoinHostPort(safeIP.String(), port)
		return dialer.DialContext(ctx, network, target)
	}
}
