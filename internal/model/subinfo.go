package model

import (
	"fmt"
	"strconv"
	"strings"
)

// SubscriptionInfo holds traffic usage and expiration metadata
// parsed from the Subscription-Userinfo HTTP header.
type SubscriptionInfo struct {
	Upload   int64 `json:"upload"`
	Download int64 `json:"download"`
	Total    int64 `json:"total"`
	Expire   int64 `json:"expire"`
	HasData  bool  `json:"has_data"`
}

// ParseSubscriptionUserinfo parses a Subscription-Userinfo header value,
// e.g. "upload=1234; download=5678; total=100000; expire=1700000000".
func ParseSubscriptionUserinfo(header string) SubscriptionInfo {
	var info SubscriptionInfo
	if strings.TrimSpace(header) == "" {
		return info
	}
	parts := strings.Split(header, ";")
	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(kv[0]))
		valStr := strings.TrimSpace(kv[1])
		val, err := strconv.ParseInt(valStr, 10, 64)
		if err != nil {
			// Handle float-formatted values gracefully
			if f, ferr := strconv.ParseFloat(valStr, 64); ferr == nil {
				val = int64(f)
			} else {
				continue
			}
		}
		switch key {
		case "upload":
			info.Upload = val
			info.HasData = true
		case "download":
			info.Download = val
			info.HasData = true
		case "total":
			info.Total = val
			info.HasData = true
		case "expire":
			info.Expire = val
			info.HasData = true
		}
	}
	return info
}

// FormatHeader formats SubscriptionInfo into a standard Subscription-Userinfo header string.
func (s SubscriptionInfo) FormatHeader() string {
	if !s.HasData {
		return ""
	}
	return fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d", s.Upload, s.Download, s.Total, s.Expire)
}

// Merge aggregates another SubscriptionInfo into s.
// Traffic counters are summed; Expire keeps the earliest positive expiration.
func (s *SubscriptionInfo) Merge(other SubscriptionInfo) {
	if !other.HasData {
		return
	}
	if !s.HasData {
		*s = other
		return
	}
	s.Upload += other.Upload
	s.Download += other.Download
	s.Total += other.Total
	if other.Expire > 0 && (s.Expire == 0 || other.Expire < s.Expire) {
		s.Expire = other.Expire
	}
}
