// Package gtag renders the Google tag (gtag.js) for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same gtag group as the PHP package.
// [Render] returns the HTML for your layout.
package gtag

import (
	"context"
	"encoding/json"
	"html/template"
	"maps"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the gtag settings group.
type Settings struct {
	// GtagID is the measurement ID (G-XXXXXXX, AW-...). Anything else = no script.
	GtagID  *string `json:"gtag_id"`
	Enabled bool    `json:"enabled"`
	// AnonymizeIP adds anonymize_ip: true to the config.
	AnonymizeIP bool `json:"anonymize_ip"`
	// AdditionalConfig holds extra gtag('config', ...) parameters.
	AdditionalConfig map[string]any `json:"additional_config"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "gtag" }

// Defaults are the values of properties without a row (the PHP settings migration's).
func (Settings) Defaults() Settings {
	return Settings{Enabled: true, AdditionalConfig: map[string]any{}}
}

// HasValidID reports whether the ID is an uppercase prefix, "-", then uppercase letters and
// digits (G-ABC123).
func (s Settings) HasValidID() bool {
	prefix, rest, ok := strings.Cut(deref(s.GtagID), "-")
	upper := func(c rune) bool { return c >= 'A' && c <= 'Z' }
	return ok && prefix != "" && rest != "" &&
		!strings.ContainsFunc(prefix, func(c rune) bool { return !upper(c) }) &&
		!strings.ContainsFunc(rest, func(c rune) bool { return !upper(c) && !(c >= '0' && c <= '9') })
}

// Script returns the gtag.js snippet, or "" when disabled or without a valid ID.
func Script(s Settings, nonce string) template.HTML {
	if !s.Enabled || !s.HasValidID() {
		return ""
	}
	id := *s.GtagID
	n := nonceAttribute(nonce)
	params := map[string]any{}
	if s.AnonymizeIP {
		params["anonymize_ip"] = true
	}
	maps.Copy(params, s.AdditionalConfig)
	config := "gtag('config', " + js(id) + ");"
	if len(params) > 0 {
		config = "gtag('config', " + js(id) + ", " + js(params) + ");"
	}
	return template.HTML(`<!-- Google tag (gtag.js) -->
<script` + n + ` async src="https://www.googletagmanager.com/gtag/js?id=` + id + `"></script>
<script` + n + `>
    window.dataLayer = window.dataLayer || [];
    function gtag(){dataLayer.push(arguments);}
    gtag('js', new Date());
    ` + config + `
</script>`)
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "&", `\u0026`, "'", `\u0027`)

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(value) != nil {
		return ""
	}
	return jsEscaper.Replace(strings.TrimSuffix(b.String(), "\n"))
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
