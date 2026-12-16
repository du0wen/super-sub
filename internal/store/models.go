package store

import (
	"time"

	"super-sub/internal/model"
)

// OperatorSpec defines a reusable or inline pipeline operator step.
type OperatorSpec struct {
	Type    string         `json:"type"` // useless, regex_include, regex_exclude, rename, emoji, dedup, sort, quick_setting, append_type, js_operator, js_filter
	Config  map[string]any `json:"config,omitempty"`
	Script  string         `json:"script,omitempty"`
	Enabled bool           `json:"enabled"`
}

// Subscription represents a managed remote or local proxy subscription.
type Subscription struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	SourceType string         `json:"source_type"` // "remote" | "local"
	URL        string         `json:"url,omitempty"`
	Content    string         `json:"content,omitempty"`
	UserAgent  string         `json:"user_agent,omitempty"`
	Operators  []OperatorSpec `json:"operators,omitempty"`
	ProfileID  string         `json:"profile_id,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// Collection aggregates multiple Subscriptions with collection-level operators.
type Collection struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	SubscriptionIDs []string       `json:"subscription_ids"`
	Operators       []OperatorSpec `json:"operators,omitempty"`
	ProfileID       string         `json:"profile_id,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// SavedOperator is a named, reusable operator or JS script stored in the library.
type SavedOperator struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Kind        string       `json:"kind"` // "builtin" | "js_operator" | "js_filter"
	Spec        OperatorSpec `json:"spec"`
	Description string       `json:"description,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// SavedProfile stores a routing profile (native YAML/JSON or imported from ACL4SSR INI).
type SavedProfile struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Profile   model.Profile `json:"profile"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// SavedRuleset stores a reusable ruleset (custom rule lines or remote URL + optional merge rules).
type SavedRuleset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	SourceType  string    `json:"source_type"` // "custom" | "remote"
	URL         string    `json:"url,omitempty"`
	Format      string    `json:"format,omitempty"`
	Content     string    `json:"content,omitempty"`
	ExtraRules  []string  `json:"extra_rules,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ShareToken exposes a Subscription or Collection at /s/{token} without leaking upstream URLs.
type ShareToken struct {
	ID            string     `json:"id"`
	Token         string     `json:"token"`
	Name          string     `json:"name"`
	ResourceType  string     `json:"resource_type"` // "subscription" | "collection"
	ResourceID    string     `json:"resource_id"`
	ProfileID     string     `json:"profile_id,omitempty"`
	DefaultTarget string     `json:"default_target,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}
