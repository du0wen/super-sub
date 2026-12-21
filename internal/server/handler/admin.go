package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"super-sub/internal/service"
	"super-sub/internal/store"
)

// AdminHandler exposes RESTful JSON endpoints under /api/v1/*.
type AdminHandler struct {
	svc *service.StatefulService
}

// NewAdminHandler creates an AdminHandler.
func NewAdminHandler(svc *service.StatefulService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

// --- Subscriptions ---

func (h *AdminHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListSubscriptions(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.Subscription{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	item, err := h.svc.GetSubscription(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AdminHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var body store.Subscription
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateSubscription(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	var body store.Subscription
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ID = chi.URLParam(r, "id")
	updated, err := h.svc.UpdateSubscription(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteSubscription(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *AdminHandler) PreviewSubscription(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("nocache")
	noCache := q == "true" || q == "1"
	res, err := h.svc.PreviewSubscription(r.Context(), chi.URLParam(r, "id"), noCache)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// --- Collections ---

func (h *AdminHandler) ListCollections(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCollections(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.Collection{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	item, err := h.svc.GetCollection(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AdminHandler) CreateCollection(w http.ResponseWriter, r *http.Request) {
	var body store.Collection
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateCollection(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateCollection(w http.ResponseWriter, r *http.Request) {
	var body store.Collection
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ID = chi.URLParam(r, "id")
	updated, err := h.svc.UpdateCollection(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) DeleteCollection(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteCollection(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *AdminHandler) PreviewCollection(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.PreviewCollection(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// --- Operators ---

func (h *AdminHandler) ListOperators(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListOperators(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.SavedOperator{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) GetOperator(w http.ResponseWriter, r *http.Request) {
	item, err := h.svc.GetOperator(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AdminHandler) CreateOperator(w http.ResponseWriter, r *http.Request) {
	var body store.SavedOperator
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateOperator(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateOperator(w http.ResponseWriter, r *http.Request) {
	var body store.SavedOperator
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ID = chi.URLParam(r, "id")
	updated, err := h.svc.UpdateOperator(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) DeleteOperator(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteOperator(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- Rulesets ---

func (h *AdminHandler) ListRulesets(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListRulesets(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.SavedRuleset{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) GetRuleset(w http.ResponseWriter, r *http.Request) {
	item, err := h.svc.GetRuleset(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AdminHandler) CreateRuleset(w http.ResponseWriter, r *http.Request) {
	var body store.SavedRuleset
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateRuleset(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateRuleset(w http.ResponseWriter, r *http.Request) {
	var body store.SavedRuleset
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ID = chi.URLParam(r, "id")
	updated, err := h.svc.UpdateRuleset(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) DeleteRuleset(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteRuleset(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *AdminHandler) PreviewRuleset(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("nocache")
	noCache := q == "true" || q == "1"
	res, err := h.svc.PreviewRuleset(r.Context(), chi.URLParam(r, "id"), noCache)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// --- Profiles ---

func (h *AdminHandler) ListProfiles(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListProfiles(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.SavedProfile{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	item, err := h.svc.GetProfile(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AdminHandler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	var body store.SavedProfile
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateProfile(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var body store.SavedProfile
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ID = chi.URLParam(r, "id")
	updated, err := h.svc.UpdateProfile(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AdminHandler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteProfile(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *AdminHandler) ImportProfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name         string `json:"name"`
		Content      string `json:"content"`
		URL          string `json:"url"`
		Format       string `json:"format"`
		SaveRulesets bool   `json:"save_rulesets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.ImportProfile(r.Context(), body.Name, body.Content, body.URL, body.Format, body.SaveRulesets)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) PreviewProfile(w http.ResponseWriter, r *http.Request) {
	var body service.ProfilePreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	res, err := h.svc.PreviewProfile(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *AdminHandler) ImportACL4SSR(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name         string `json:"name"`
		Content      string `json:"content"`
		URL          string `json:"url"`
		SaveRulesets bool   `json:"save_rulesets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.ImportProfile(r.Context(), body.Name, body.Content, body.URL, "acl4ssr", body.SaveRulesets)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// --- Share Tokens ---

func (h *AdminHandler) ListTokens(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListShareTokens(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []store.ShareToken{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AdminHandler) CreateToken(w http.ResponseWriter, r *http.Request) {
	var body store.ShareToken
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	created, err := h.svc.CreateShareToken(r.Context(), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AdminHandler) DeleteToken(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteShareToken(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
