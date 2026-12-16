package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"super-sub/internal/model"
	"super-sub/internal/store"
)

func marshalJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalJSON[T any](raw string) (T, error) {
	var v T
	if raw == "" {
		return v, nil
	}
	err := json.Unmarshal([]byte(raw), &v)
	return v, err
}

func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrNotFound
	}
	return err
}

// --- Subscriptions ---

func (s *SQLiteStore) ListSubscriptions(ctx context.Context) ([]store.Subscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, source_type, url, content, user_agent, operators_json, profile_id, created_at, updated_at FROM subscriptions ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetSubscription(ctx context.Context, id string) (store.Subscription, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, source_type, url, content, user_agent, operators_json, profile_id, created_at, updated_at FROM subscriptions WHERE id = ?`, id)
	sub, err := scanSubscription(row)
	if err != nil {
		return store.Subscription{}, mapErr(err)
	}
	return sub, nil
}

func (s *SQLiteStore) CreateSubscription(ctx context.Context, sub store.Subscription) (store.Subscription, error) {
	now := time.Now().UTC()
	sub.CreatedAt = now
	sub.UpdatedAt = now
	opsJSON, err := marshalJSON(sub.Operators)
	if err != nil {
		return store.Subscription{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO subscriptions (id, name, source_type, url, content, user_agent, operators_json, profile_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sub.ID, sub.Name, sub.SourceType, sub.URL, sub.Content, sub.UserAgent, opsJSON, sub.ProfileID, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.Subscription{}, err
	}
	return sub, nil
}

func (s *SQLiteStore) UpdateSubscription(ctx context.Context, sub store.Subscription) (store.Subscription, error) {
	now := time.Now().UTC()
	sub.UpdatedAt = now
	opsJSON, err := marshalJSON(sub.Operators)
	if err != nil {
		return store.Subscription{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE subscriptions SET name=?, source_type=?, url=?, content=?, user_agent=?, operators_json=?, profile_id=?, updated_at=? WHERE id=?`,
		sub.Name, sub.SourceType, sub.URL, sub.Content, sub.UserAgent, opsJSON, sub.ProfileID, now.Format(time.RFC3339Nano), sub.ID,
	)
	if err != nil {
		return store.Subscription{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.Subscription{}, store.ErrNotFound
	}
	return s.GetSubscription(ctx, sub.ID)
}

func (s *SQLiteStore) DeleteSubscription(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM subscriptions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSubscription(sc scanner) (store.Subscription, error) {
	var sub store.Subscription
	var opsJSON, createdStr, updatedStr string
	if err := sc.Scan(&sub.ID, &sub.Name, &sub.SourceType, &sub.URL, &sub.Content, &sub.UserAgent, &opsJSON, &sub.ProfileID, &createdStr, &updatedStr); err != nil {
		return store.Subscription{}, err
	}
	ops, err := unmarshalJSON[[]store.OperatorSpec](opsJSON)
	if err != nil {
		return store.Subscription{}, fmt.Errorf("unmarshal operators: %w", err)
	}
	sub.Operators = ops
	sub.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	sub.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return sub, nil
}

// --- Collections ---

func (s *SQLiteStore) ListCollections(ctx context.Context) ([]store.Collection, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, subscription_ids_json, operators_json, profile_id, created_at, updated_at FROM collections ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Collection
	for rows.Next() {
		c, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetCollection(ctx context.Context, id string) (store.Collection, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, subscription_ids_json, operators_json, profile_id, created_at, updated_at FROM collections WHERE id = ?`, id)
	c, err := scanCollection(row)
	if err != nil {
		return store.Collection{}, mapErr(err)
	}
	return c, nil
}

func (s *SQLiteStore) CreateCollection(ctx context.Context, col store.Collection) (store.Collection, error) {
	now := time.Now().UTC()
	col.CreatedAt = now
	col.UpdatedAt = now
	subIDsJSON, err := marshalJSON(col.SubscriptionIDs)
	if err != nil {
		return store.Collection{}, err
	}
	opsJSON, err := marshalJSON(col.Operators)
	if err != nil {
		return store.Collection{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO collections (id, name, subscription_ids_json, operators_json, profile_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		col.ID, col.Name, subIDsJSON, opsJSON, col.ProfileID, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.Collection{}, err
	}
	return col, nil
}

func (s *SQLiteStore) UpdateCollection(ctx context.Context, col store.Collection) (store.Collection, error) {
	now := time.Now().UTC()
	subIDsJSON, err := marshalJSON(col.SubscriptionIDs)
	if err != nil {
		return store.Collection{}, err
	}
	opsJSON, err := marshalJSON(col.Operators)
	if err != nil {
		return store.Collection{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE collections SET name=?, subscription_ids_json=?, operators_json=?, profile_id=?, updated_at=? WHERE id=?`,
		col.Name, subIDsJSON, opsJSON, col.ProfileID, now.Format(time.RFC3339Nano), col.ID,
	)
	if err != nil {
		return store.Collection{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.Collection{}, store.ErrNotFound
	}
	return s.GetCollection(ctx, col.ID)
}

func (s *SQLiteStore) DeleteCollection(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanCollection(sc scanner) (store.Collection, error) {
	var col store.Collection
	var subIDsJSON, opsJSON, createdStr, updatedStr string
	if err := sc.Scan(&col.ID, &col.Name, &subIDsJSON, &opsJSON, &col.ProfileID, &createdStr, &updatedStr); err != nil {
		return store.Collection{}, err
	}
	col.SubscriptionIDs, _ = unmarshalJSON[[]string](subIDsJSON)
	col.Operators, _ = unmarshalJSON[[]store.OperatorSpec](opsJSON)
	col.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	col.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return col, nil
}

// --- Saved Operators ---

func (s *SQLiteStore) ListOperators(ctx context.Context) ([]store.SavedOperator, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, kind, spec_json, description, created_at, updated_at FROM operators ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SavedOperator
	for rows.Next() {
		op, err := scanOperator(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetOperator(ctx context.Context, id string) (store.SavedOperator, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, kind, spec_json, description, created_at, updated_at FROM operators WHERE id = ?`, id)
	op, err := scanOperator(row)
	if err != nil {
		return store.SavedOperator{}, mapErr(err)
	}
	return op, nil
}

func (s *SQLiteStore) CreateOperator(ctx context.Context, op store.SavedOperator) (store.SavedOperator, error) {
	now := time.Now().UTC()
	op.CreatedAt = now
	op.UpdatedAt = now
	specJSON, err := marshalJSON(op.Spec)
	if err != nil {
		return store.SavedOperator{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO operators (id, name, kind, spec_json, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		op.ID, op.Name, op.Kind, specJSON, op.Description, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.SavedOperator{}, err
	}
	return op, nil
}

func (s *SQLiteStore) UpdateOperator(ctx context.Context, op store.SavedOperator) (store.SavedOperator, error) {
	now := time.Now().UTC()
	specJSON, err := marshalJSON(op.Spec)
	if err != nil {
		return store.SavedOperator{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE operators SET name=?, kind=?, spec_json=?, description=?, updated_at=? WHERE id=?`,
		op.Name, op.Kind, specJSON, op.Description, now.Format(time.RFC3339Nano), op.ID,
	)
	if err != nil {
		return store.SavedOperator{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.SavedOperator{}, store.ErrNotFound
	}
	return s.GetOperator(ctx, op.ID)
}

func (s *SQLiteStore) DeleteOperator(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM operators WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanOperator(sc scanner) (store.SavedOperator, error) {
	var op store.SavedOperator
	var specJSON, createdStr, updatedStr string
	if err := sc.Scan(&op.ID, &op.Name, &op.Kind, &specJSON, &op.Description, &createdStr, &updatedStr); err != nil {
		return store.SavedOperator{}, err
	}
	spec, err := unmarshalJSON[store.OperatorSpec](specJSON)
	if err != nil {
		return store.SavedOperator{}, err
	}
	op.Spec = spec
	op.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	op.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return op, nil
}

// --- Saved Rulesets ---

func (s *SQLiteStore) ListRulesets(ctx context.Context) ([]store.SavedRuleset, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, source_type, url, format, content, extra_rules_json, created_at, updated_at FROM rulesets ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SavedRuleset
	for rows.Next() {
		rs, err := scanRuleset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rs)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetRuleset(ctx context.Context, id string) (store.SavedRuleset, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, description, source_type, url, format, content, extra_rules_json, created_at, updated_at FROM rulesets WHERE id = ?`, id)
	rs, err := scanRuleset(row)
	if err != nil {
		return store.SavedRuleset{}, mapErr(err)
	}
	return rs, nil
}

func (s *SQLiteStore) CreateRuleset(ctx context.Context, rs store.SavedRuleset) (store.SavedRuleset, error) {
	now := time.Now().UTC()
	rs.CreatedAt = now
	rs.UpdatedAt = now
	extraJSON, err := marshalJSON(rs.ExtraRules)
	if err != nil {
		return store.SavedRuleset{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO rulesets (id, name, description, source_type, url, format, content, extra_rules_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rs.ID, rs.Name, rs.Description, rs.SourceType, rs.URL, rs.Format, rs.Content, extraJSON, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.SavedRuleset{}, err
	}
	return rs, nil
}

func (s *SQLiteStore) UpdateRuleset(ctx context.Context, rs store.SavedRuleset) (store.SavedRuleset, error) {
	now := time.Now().UTC()
	extraJSON, err := marshalJSON(rs.ExtraRules)
	if err != nil {
		return store.SavedRuleset{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE rulesets SET name=?, description=?, source_type=?, url=?, format=?, content=?, extra_rules_json=?, updated_at=? WHERE id=?`,
		rs.Name, rs.Description, rs.SourceType, rs.URL, rs.Format, rs.Content, extraJSON, now.Format(time.RFC3339Nano), rs.ID,
	)
	if err != nil {
		return store.SavedRuleset{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.SavedRuleset{}, store.ErrNotFound
	}
	return s.GetRuleset(ctx, rs.ID)
}

func (s *SQLiteStore) DeleteRuleset(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM rulesets WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanRuleset(sc scanner) (store.SavedRuleset, error) {
	var rs store.SavedRuleset
	var extraJSON, createdStr, updatedStr string
	if err := sc.Scan(&rs.ID, &rs.Name, &rs.Description, &rs.SourceType, &rs.URL, &rs.Format, &rs.Content, &extraJSON, &createdStr, &updatedStr); err != nil {
		return store.SavedRuleset{}, err
	}
	extra, err := unmarshalJSON[[]string](extraJSON)
	if err != nil {
		return store.SavedRuleset{}, err
	}
	rs.ExtraRules = extra
	rs.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	rs.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return rs, nil
}

// --- Saved Profiles ---

func (s *SQLiteStore) ListProfiles(ctx context.Context) ([]store.SavedProfile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, profile_json, created_at, updated_at FROM profiles ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SavedProfile
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetProfile(ctx context.Context, id string) (store.SavedProfile, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, profile_json, created_at, updated_at FROM profiles WHERE id = ?`, id)
	p, err := scanProfile(row)
	if err != nil {
		return store.SavedProfile{}, mapErr(err)
	}
	return p, nil
}

func (s *SQLiteStore) CreateProfile(ctx context.Context, prof store.SavedProfile) (store.SavedProfile, error) {
	now := time.Now().UTC()
	prof.CreatedAt = now
	prof.UpdatedAt = now
	profJSON, err := marshalJSON(prof.Profile)
	if err != nil {
		return store.SavedProfile{}, err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO profiles (id, name, profile_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		prof.ID, prof.Name, profJSON, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.SavedProfile{}, err
	}
	return prof, nil
}

func (s *SQLiteStore) UpdateProfile(ctx context.Context, prof store.SavedProfile) (store.SavedProfile, error) {
	now := time.Now().UTC()
	profJSON, err := marshalJSON(prof.Profile)
	if err != nil {
		return store.SavedProfile{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE profiles SET name=?, profile_json=?, updated_at=? WHERE id=?`,
		prof.Name, profJSON, now.Format(time.RFC3339Nano), prof.ID,
	)
	if err != nil {
		return store.SavedProfile{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.SavedProfile{}, store.ErrNotFound
	}
	return s.GetProfile(ctx, prof.ID)
}

func (s *SQLiteStore) DeleteProfile(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM profiles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanProfile(sc scanner) (store.SavedProfile, error) {
	var sp store.SavedProfile
	var profJSON, createdStr, updatedStr string
	if err := sc.Scan(&sp.ID, &sp.Name, &profJSON, &createdStr, &updatedStr); err != nil {
		return store.SavedProfile{}, err
	}
	prof, err := unmarshalJSON[model.Profile](profJSON)
	if err != nil {
		return store.SavedProfile{}, err
	}
	sp.Profile = prof
	sp.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	sp.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return sp, nil
}

// --- Share Tokens ---

func (s *SQLiteStore) ListShareTokens(ctx context.Context) ([]store.ShareToken, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, token, name, resource_type, resource_id, profile_id, default_target, expires_at, created_at FROM share_tokens ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ShareToken
	for rows.Next() {
		st, err := scanShareToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetShareTokenByToken(ctx context.Context, token string) (store.ShareToken, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, token, name, resource_type, resource_id, profile_id, default_target, expires_at, created_at FROM share_tokens WHERE token = ?`, token)
	st, err := scanShareToken(row)
	if err != nil {
		return store.ShareToken{}, mapErr(err)
	}
	return st, nil
}

func (s *SQLiteStore) CreateShareToken(ctx context.Context, st store.ShareToken) (store.ShareToken, error) {
	now := time.Now().UTC()
	st.CreatedAt = now
	var exp sql.NullString
	if st.ExpiresAt != nil {
		exp = sql.NullString{String: st.ExpiresAt.UTC().Format(time.RFC3339Nano), Valid: true}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO share_tokens (id, token, name, resource_type, resource_id, profile_id, default_target, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		st.ID, st.Token, st.Name, st.ResourceType, st.ResourceID, st.ProfileID, st.DefaultTarget, exp, now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return store.ShareToken{}, err
	}
	return st, nil
}

func (s *SQLiteStore) DeleteShareToken(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM share_tokens WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func scanShareToken(sc scanner) (store.ShareToken, error) {
	var st store.ShareToken
	var exp sql.NullString
	var createdStr string
	if err := sc.Scan(&st.ID, &st.Token, &st.Name, &st.ResourceType, &st.ResourceID, &st.ProfileID, &st.DefaultTarget, &exp, &createdStr); err != nil {
		return store.ShareToken{}, err
	}
	if exp.Valid && exp.String != "" {
		if t, err := time.Parse(time.RFC3339Nano, exp.String); err == nil {
			st.ExpiresAt = &t
		}
	}
	st.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	return st, nil
}
