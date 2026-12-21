package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"super-sub/internal/config"
	"super-sub/internal/server/handler"
	"super-sub/internal/server/middleware"
	"super-sub/internal/service"
)

// NewRouter builds the chi HTTP router for super-sub.
// When statefulSvc is non-nil (full mode), /s/{token} and /api/v1/* are mounted.
func NewRouter(cfg config.Config, convertSvc *service.ConvertService, statefulSvc *service.StatefulService) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	h := handler.NewStatelessHandler(convertSvc, cfg.Mode)

	// Health & meta
	r.Get("/healthz", h.Healthz)
	r.Get("/version", h.Version)

	// Stateless conversion & utility endpoints
	r.Route("/convert", func(cr chi.Router) {
		cr.Get("/config", h.ConvertConfig)
		cr.Head("/config", h.ConvertConfig)
		cr.Get("/nodes", h.ConvertNodes)
		cr.Head("/nodes", h.ConvertNodes)
		cr.Get("/rules", h.ConvertRules)
		cr.Head("/rules", h.ConvertRules)
		cr.Post("/template", h.ConvertTemplate)
	})

	// OpenAPI 3.1 contract
	r.Get("/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
		if _, err := os.Stat("api/openapi.yaml"); err == nil {
			w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
			http.ServeFile(w, req, "api/openapi.yaml")
			return
		}
		http.NotFound(w, req)
	})

	// Stateful share distribution (mounted only in full mode)
	if statefulSvc != nil {
		shareH := handler.NewShareHandler(statefulSvc)
		r.Route("/s/{token}", func(sr chi.Router) {
			sr.Get("/", shareH.ServeConfig)
			sr.Head("/", shareH.ServeConfig)
			sr.Get("/nodes", shareH.ServeNodes)
			sr.Head("/nodes", shareH.ServeNodes)
			sr.Get("/rules", shareH.ServeRules)
			sr.Head("/rules", shareH.ServeRules)
		})
	}

	// Management API (protected by optional API token)
	r.Route("/api/v1", func(api chi.Router) {
		api.Use(middleware.APIToken(cfg.APIToken))
		api.Post("/cache/flush", h.FlushCache)

		if statefulSvc != nil {
			adminH := handler.NewAdminHandler(statefulSvc)

			api.Get("/subscriptions", adminH.ListSubscriptions)
			api.Post("/subscriptions", adminH.CreateSubscription)
			api.Get("/subscriptions/{id}", adminH.GetSubscription)
			api.Put("/subscriptions/{id}", adminH.UpdateSubscription)
			api.Delete("/subscriptions/{id}", adminH.DeleteSubscription)
			api.Post("/subscriptions/{id}/preview", adminH.PreviewSubscription)

			api.Get("/collections", adminH.ListCollections)
			api.Post("/collections", adminH.CreateCollection)
			api.Get("/collections/{id}", adminH.GetCollection)
			api.Put("/collections/{id}", adminH.UpdateCollection)
			api.Delete("/collections/{id}", adminH.DeleteCollection)
			api.Post("/collections/{id}/preview", adminH.PreviewCollection)

			api.Get("/operators", adminH.ListOperators)
			api.Post("/operators", adminH.CreateOperator)
			api.Get("/operators/{id}", adminH.GetOperator)
			api.Put("/operators/{id}", adminH.UpdateOperator)
			api.Delete("/operators/{id}", adminH.DeleteOperator)

			api.Get("/rulesets", adminH.ListRulesets)
			api.Post("/rulesets", adminH.CreateRuleset)
			api.Get("/rulesets/{id}", adminH.GetRuleset)
			api.Put("/rulesets/{id}", adminH.UpdateRuleset)
			api.Delete("/rulesets/{id}", adminH.DeleteRuleset)
			api.Post("/rulesets/{id}/preview", adminH.PreviewRuleset)

			api.Get("/profiles", adminH.ListProfiles)
			api.Post("/profiles", adminH.CreateProfile)
			api.Post("/profiles/import", adminH.ImportProfile)
			api.Post("/profiles/import-acl4ssr", adminH.ImportACL4SSR)
			api.Post("/profiles/preview", adminH.PreviewProfile)
			api.Get("/profiles/{id}", adminH.GetProfile)
			api.Put("/profiles/{id}", adminH.UpdateProfile)
			api.Delete("/profiles/{id}", adminH.DeleteProfile)

			api.Get("/shares", adminH.ListTokens)
			api.Post("/shares", adminH.CreateToken)
			api.Delete("/shares/{id}", adminH.DeleteToken)
		}
	})

	// Optional static Web UI directory (--web-dir)
	if cfg.WebDir != "" {
		mountStaticUI(r, cfg.WebDir)
	}

	return r
}

func mountStaticUI(r chi.Router, webDir string) {
	fs := http.FileServer(http.Dir(webDir))
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		rel := strings.TrimPrefix(req.URL.Path, "/")
		full := filepath.Join(webDir, filepath.Clean("/"+rel))
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, req)
			return
		}
		// Fallback to index.html for SPA routing
		indexPath := filepath.Join(webDir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			http.ServeFile(w, req, indexPath)
			return
		}
		http.NotFound(w, req)
	})
}
