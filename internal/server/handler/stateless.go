package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/pipeline"
	"super-sub/internal/service"
)

// Version is set at build time or defaults to dev.
var Version = "0.1.0-dev"

// StatelessHandler serves /sub, /version, /healthz, /flushcache, and format aliases.
type StatelessHandler struct {
	svc  *service.ConvertService
	mode string
}

// NewStatelessHandler creates a StatelessHandler.
func NewStatelessHandler(svc *service.ConvertService, mode string) *StatelessHandler {
	return &StatelessHandler{svc: svc, mode: mode}
}

func (h *StatelessHandler) Version(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "super-sub %s (mode=%s)\n", Version, h.mode)
}

func (h *StatelessHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (h *StatelessHandler) FlushCache(w http.ResponseWriter, _ *http.Request) {
	h.svc.FlushCache()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"status":"flushed"}`))
}

// ConvertConfig handles GET/HEAD /convert/config (nodes + rules).
func (h *StatelessHandler) ConvertConfig(w http.ResponseWriter, r *http.Request) {
	h.handleConvert(w, r, false)
}

// ConvertNodes handles GET/HEAD /convert/nodes (nodes list only).
func (h *StatelessHandler) ConvertNodes(w http.ResponseWriter, r *http.Request) {
	h.handleConvert(w, r, true)
}

func (h *StatelessHandler) handleConvert(w http.ResponseWriter, r *http.Request, listOnly bool) {
	q := r.URL.Query()
	rawURL := q.Get("url")
	if strings.TrimSpace(rawURL) == "" {
		http.Error(w, `{"error":"missing required query parameter: url"}`, http.StatusBadRequest)
		return
	}

	target := q.Get("target")

	var emojiPtr *bool
	if q.Has("emoji") {
		b := parseQueryBool(q.Get("emoji"))
		emojiPtr = &b
	}

	expand := true
	if q.Has("expand") {
		expand = parseQueryBool(q.Get("expand"))
	}

	req := service.ConvertRequest{
		Sources:           pipeline.SplitPipesOrNewlines(rawURL),
		Target:            target,
		UserAgent:         r.UserAgent(),
		FetchUA:           q.Get("ua"),
		ConfigURL:         q.Get("config"),
		ExpandRules:       expand,
		ListOnly:          listOnly || parseQueryBool(q.Get("list")),
		FilterUnsupported: parseQueryBool(q.Get("fdn")),
		NoCache:           parseQueryBool(q.Get("nocache")),
		Filename:          q.Get("filename"),
		PipelineOpts: pipeline.ConvertOptions{
			RemoveUseless:  parseQueryBool(q.Get("useless")),
			Include:        pipeline.SplitPipesOrNewlines(q.Get("include")),
			Exclude:        pipeline.SplitPipesOrNewlines(q.Get("exclude")),
			IncludeTypes:   splitComma(q.Get("include_types")),
			ExcludeTypes:   splitComma(q.Get("exclude_types")),
			IncludeRegions: splitComma(q.Get("include_regions")),
			ExcludeRegions: splitComma(q.Get("exclude_regions")),
			Rename:         pipeline.SplitPipesOrNewlines(q.Get("rename")),
			Emoji:          emojiPtr,
			AppendType:     parseQueryBool(q.Get("append_type")),
			UDP:            parseQueryTriBool(q, "udp"),
			TFO:            parseQueryTriBool(q, "tfo"),
			SkipCertVerify: parseQueryTriBool(q, "scv"),
			Sort:           parseQueryBool(q.Get("sort")),
			SortDesc:       parseQueryBool(q.Get("sort_desc")),
			Dedup:          parseQueryBool(q.Get("dedup")),
		},
	}

	res, err := h.svc.Convert(r.Context(), req)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
		return
	}

	if res.SubInfo.HasData {
		w.Header().Set("Subscription-Userinfo", res.SubInfo.FormatHeader())
	}
	if res.Filename != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(res.Filename)))
	}
	w.Header().Set("Content-Type", res.ContentType)
	w.Header().Set("X-Proxy-Count", fmt.Sprint(res.ProxyCount))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(res.Body)
	}
}

// ConvertRules handles GET/HEAD /convert/rules?url=...&target=...&format=...&group=...&no_resolve=...
func (h *StatelessHandler) ConvertRules(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	srcURL := strings.TrimSpace(q.Get("url"))
	if srcURL == "" {
		http.Error(w, `{"error":"missing required query parameter: url"}`, http.StatusBadRequest)
		return
	}
	target := q.Get("target")
	if target == "" {
		target = q.Get("type")
	}
	if target == "" {
		target = "clash"
	}

	out, ct, err := h.svc.ConvertRuleset(
		r.Context(),
		srcURL,
		q.Get("format"),
		target,
		q.Get("group"),
		parseQueryBool(q.Get("no_resolve")),
		parseQueryBool(q.Get("nocache")),
	)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(out)
	}
}

// ConvertTemplate handles POST /convert/template with JSON body {"template": "...", "vars": {...}}.
func (h *StatelessHandler) ConvertTemplate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Template string         `json:"template"`
		Vars     map[string]any `json:"vars"`
	}
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&body); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":%q}`, "invalid json body: "+err.Error()), http.StatusBadRequest)
		return
	}
	normalizeJSONNumbers(body.Vars)
	out, err := h.svc.RenderTemplate(r.Context(), body.Template, body.Vars)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(out))
}

func normalizeJSONNumbers(m map[string]any) {
	for k, v := range m {
		switch x := v.(type) {
		case json.Number:
			if i, err := x.Int64(); err == nil {
				m[k] = i
			} else if f, err := x.Float64(); err == nil {
				m[k] = f
			}
		case map[string]any:
			normalizeJSONNumbers(x)
		}
	}
}

func parseQueryBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func parseQueryTriBool(q url.Values, key string) model.TriBool {
	if !q.Has(key) {
		return model.TriUnset
	}
	return model.FromBool(parseQueryBool(q.Get(key)))
}

func splitComma(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
