package model

// Rule represents a normalized routing rule AST entry.
type Rule struct {
	Type      string `json:"type"` // DOMAIN, DOMAIN-SUFFIX, DOMAIN-KEYWORD, IP-CIDR, IP-CIDR6, GEOIP, MATCH, etc.
	Value     string `json:"value"`
	Policy    string `json:"policy,omitempty"`
	NoResolve bool   `json:"no_resolve,omitempty"`
}
