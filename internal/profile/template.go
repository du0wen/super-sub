package profile

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/flosch/pongo2/v6"
)

// TemplateRenderer renders a template string with a variable context.
type TemplateRenderer interface {
	Render(tpl string, vars map[string]any) (string, error)
}

type noopLoader struct{}

func (noopLoader) Abs(base, name string) string { return name }
func (noopLoader) Get(path string) (io.Reader, error) {
	return nil, fmt.Errorf("filesystem template includes are disabled")
}

// Pongo2Renderer renders Jinja2/Inja-compatible templates in an isolated memory-only pongo2 set.
type Pongo2Renderer struct {
	set *pongo2.TemplateSet
}

// NewPongo2Renderer creates a locked-down Pongo2Renderer with safe helper functions.
func NewPongo2Renderer() *Pongo2Renderer {
	set := pongo2.NewSet("memory", noopLoader{})
	return &Pongo2Renderer{set: set}
}

func (r *Pongo2Renderer) Render(tpl string, vars map[string]any) (string, error) {
	t, err := r.set.FromString(tpl)
	if err != nil {
		return "", fmt.Errorf("compile template: %w", err)
	}

	ctx := pongo2.Context{}
	for k, v := range vars {
		ctx[k] = v
	}
	// Inject safe helper functions compatible with Inja/Jinja2 style templates
	ctx["default"] = func(val any, fallback any) any {
		if val == nil {
			return fallback
		}
		if s, ok := val.(string); ok && strings.TrimSpace(s) == "" {
			return fallback
		}
		return val
	}
	ctx["trim"] = strings.TrimSpace
	ctx["lower"] = strings.ToLower
	ctx["upper"] = strings.ToUpper

	var buf bytes.Buffer
	if err := t.ExecuteWriter(ctx, &buf); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}
