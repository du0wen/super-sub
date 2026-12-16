package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"super-sub/internal/service"
	"super-sub/internal/store"
)

// ShareHandler serves /s/{token}, /s/{token}/nodes, and /s/{token}/rules.
type ShareHandler struct {
	svc *service.StatefulService
}

// NewShareHandler creates a ShareHandler.
func NewShareHandler(svc *service.StatefulService) *ShareHandler {
	return &ShareHandler{svc: svc}
}

// ServeConfig handles GET/HEAD /s/{token} (full config: nodes + rules).
func (h *ShareHandler) ServeConfig(w http.ResponseWriter, r *http.Request) {
	h.serveResolved(w, r, false)
}

// ServeNodes handles GET/HEAD /s/{token}/nodes (nodes list only).
func (h *ShareHandler) ServeNodes(w http.ResponseWriter, r *http.Request) {
	h.serveResolved(w, r, true)
}

func (h *ShareHandler) serveResolved(w http.ResponseWriter, r *http.Request, listOnly bool) {
	token := chi.URLParam(r, "token")
	q := r.URL.Query()
	expand := true
	if q.Has("expand") {
		expand = parseQueryBool(q.Get("expand"))
	}

	res, err := h.svc.ResolveShare(
		r.Context(),
		token,
		q.Get("target"),
		listOnly || parseQueryBool(q.Get("list")),
		expand,
		parseQueryBool(q.Get("nocache")),
		r.UserAgent(),
	)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, `{"error":"share token not found or expired"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
		return
	}

	if res.SubInfo.HasData {
		w.Header().Set("Subscription-Userinfo", res.SubInfo.FormatHeader())
	}
	filename := q.Get("filename")
	if filename == "" {
		filename = res.Filename
	}
	if filename != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(filename)))
	}
	w.Header().Set("Content-Type", res.ContentType)
	w.Header().Set("X-Proxy-Count", fmt.Sprint(res.ProxyCount))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(res.Body)
	}
}

// ServeRules handles GET/HEAD /s/{token}/rules (bound profile rules only).
func (h *ShareHandler) ServeRules(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	q := r.URL.Query()
	target := q.Get("target")
	if target == "" {
		target = q.Get("type")
	}

	out, ct, err := h.svc.ResolveShareRules(
		r.Context(),
		token,
		target,
		parseQueryBool(q.Get("nocache")),
		r.UserAgent(),
	)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, `{"error":"share token not found or expired"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(out)
	}
}
