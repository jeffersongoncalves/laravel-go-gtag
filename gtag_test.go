package gtag_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	gtag "github.com/jeffersongoncalves/laravel-go-gtag"
)

func valid(id string) gtag.Settings {
	s := gtag.Settings{}.Defaults()
	s.GtagID = new(id)
	return s
}

func TestRendersTheTagWithConfigParams(t *testing.T) {
	s := valid("G-ABC123")
	if html := string(gtag.Script(s, "")); !strings.Contains(html, `gtag('config', "G-ABC123");`) {
		t.Fatal(html)
	}

	s.AnonymizeIP = true
	s.AdditionalConfig["send_page_view"] = false
	html := string(gtag.Script(s, "n"))
	if !strings.Contains(html, `<script nonce="n" async src="https://www.googletagmanager.com/gtag/js?id=G-ABC123"></script>`) ||
		!strings.Contains(html, `gtag('config', "G-ABC123", {"anonymize_ip":true,"send_page_view":false});`) {
		t.Fatal(html)
	}
}

func TestRendersNothingWhenDisabledOrInvalid(t *testing.T) {
	s := valid("G-ABC123")
	s.Enabled = false
	if html := string(gtag.Script(s, "")); html != "" {
		t.Fatal(html)
	}
	for _, id := range []string{"", "G-", "g-abc", "G-ab1", "GABC"} {
		if html := string(gtag.Script(valid(id), "")); html != "" {
			t.Fatal(id)
		}
	}
	if html := string(gtag.Script(gtag.Settings{}.Defaults(), "")); html != "" {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := gtag.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, func() gtag.Settings { s := gtag.Settings{}.Defaults(); s.GtagID = new("G-ABC123"); return s }()); err != nil {
		t.Fatal(err)
	}
	html, err = gtag.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
