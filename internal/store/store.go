package store

import (
	"context"
	"errors"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")

// Store defines the persistence contract for stateful super-sub deployments.
type Store interface {
	Close() error

	// Subscriptions
	ListSubscriptions(ctx context.Context) ([]Subscription, error)
	GetSubscription(ctx context.Context, id string) (Subscription, error)
	CreateSubscription(ctx context.Context, sub Subscription) (Subscription, error)
	UpdateSubscription(ctx context.Context, sub Subscription) (Subscription, error)
	DeleteSubscription(ctx context.Context, id string) error

	// Collections
	ListCollections(ctx context.Context) ([]Collection, error)
	GetCollection(ctx context.Context, id string) (Collection, error)
	CreateCollection(ctx context.Context, col Collection) (Collection, error)
	UpdateCollection(ctx context.Context, col Collection) (Collection, error)
	DeleteCollection(ctx context.Context, id string) error

	// Saved Operators
	ListOperators(ctx context.Context) ([]SavedOperator, error)
	GetOperator(ctx context.Context, id string) (SavedOperator, error)
	CreateOperator(ctx context.Context, op SavedOperator) (SavedOperator, error)
	UpdateOperator(ctx context.Context, op SavedOperator) (SavedOperator, error)
	DeleteOperator(ctx context.Context, id string) error

	// Saved Profiles
	ListProfiles(ctx context.Context) ([]SavedProfile, error)
	GetProfile(ctx context.Context, id string) (SavedProfile, error)
	CreateProfile(ctx context.Context, prof SavedProfile) (SavedProfile, error)
	UpdateProfile(ctx context.Context, prof SavedProfile) (SavedProfile, error)
	DeleteProfile(ctx context.Context, id string) error

	// Saved Rulesets
	ListRulesets(ctx context.Context) ([]SavedRuleset, error)
	GetRuleset(ctx context.Context, id string) (SavedRuleset, error)
	CreateRuleset(ctx context.Context, rs SavedRuleset) (SavedRuleset, error)
	UpdateRuleset(ctx context.Context, rs SavedRuleset) (SavedRuleset, error)
	DeleteRuleset(ctx context.Context, id string) error

	// Share Tokens
	ListShareTokens(ctx context.Context) ([]ShareToken, error)
	GetShareTokenByToken(ctx context.Context, token string) (ShareToken, error)
	CreateShareToken(ctx context.Context, st ShareToken) (ShareToken, error)
	DeleteShareToken(ctx context.Context, id string) error
}
