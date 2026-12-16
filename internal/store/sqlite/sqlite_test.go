package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"super-sub/internal/model"
	"super-sub/internal/store"
	"super-sub/internal/store/sqlite"
)

func TestSQLiteStoreCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()

	// Subscriptions
	sub, err := st.CreateSubscription(ctx, store.Subscription{
		ID:         "sub-1",
		Name:       "MySub",
		SourceType: "remote",
		URL:        "https://example.com/sub",
		Operators: []store.OperatorSpec{
			{Type: "emoji", Config: map[string]any{"add": true}, Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sub.Name != "MySub" || len(sub.Operators) != 1 {
		t.Fatalf("unexpected created sub: %+v", sub)
	}
	sub.Name = "MySubUpdated"
	updated, err := st.UpdateSubscription(ctx, sub)
	if err != nil || updated.Name != "MySubUpdated" {
		t.Fatalf("UpdateSubscription failed: %+v %v", updated, err)
	}

	// Collections
	col, err := st.CreateCollection(ctx, store.Collection{
		ID:              "col-1",
		Name:            "AllSubs",
		SubscriptionIDs: []string{"sub-1"},
	})
	if err != nil || len(col.SubscriptionIDs) != 1 {
		t.Fatalf("CreateCollection failed: %+v %v", col, err)
	}

	// Operators
	op, err := st.CreateOperator(ctx, store.SavedOperator{
		ID:   "op-1",
		Name: "PrefixVIP",
		Kind: "js_operator",
		Spec: store.OperatorSpec{Type: "js_operator", Script: "function operator(p){return p;}", Enabled: true},
	})
	if err != nil || op.Name != "PrefixVIP" {
		t.Fatalf("CreateOperator failed: %+v %v", op, err)
	}

	// Profiles
	prof, err := st.CreateProfile(ctx, store.SavedProfile{
		ID:   "prof-1",
		Name: "DefaultProfile",
		Profile: model.Profile{
			Name:   "DefaultProfile",
			Groups: []model.ProxyGroup{{Name: "Proxy", Type: "select", Proxies: []string{"DIRECT"}}},
		},
	})
	if err != nil || len(prof.Profile.Groups) != 1 {
		t.Fatalf("CreateProfile failed: %+v %v", prof, err)
	}

	// SavedRulesets
	rs, err := st.CreateRuleset(ctx, store.SavedRuleset{
		ID:         "rs-1",
		Name:       "CustomLAN",
		SourceType: "custom",
		Content:    "DOMAIN-SUFFIX,local\nIP-CIDR,192.168.0.0/16",
		ExtraRules: []string{"DOMAIN,router.asus.com"},
	})
	if err != nil || rs.Name != "CustomLAN" || len(rs.ExtraRules) != 1 {
		t.Fatalf("CreateRuleset failed: %+v %v", rs, err)
	}
	rsList, err := st.ListRulesets(ctx)
	if err != nil || len(rsList) != 1 {
		t.Fatalf("ListRulesets failed: %+v %v", rsList, err)
	}

	// ShareTokens
	exp := time.Now().Add(time.Hour)
	tok, err := st.CreateShareToken(ctx, store.ShareToken{
		ID:           "tok-1",
		Token:        "secret-token-123",
		Name:         "MyShare",
		ResourceType: "subscription",
		ResourceID:   "sub-1",
		ExpiresAt:    &exp,
	})
	if err != nil {
		t.Fatal(err)
	}
	gotTok, err := st.GetShareTokenByToken(ctx, tok.Token)
	if err != nil || gotTok.ID != "tok-1" {
		t.Fatalf("GetShareTokenByToken failed: %+v %v", gotTok, err)
	}

	// Delete & ErrNotFound
	if err := st.DeleteSubscription(ctx, "sub-1"); err != nil {
		t.Fatal(err)
	}
	_, err = st.GetSubscription(ctx, "sub-1")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
