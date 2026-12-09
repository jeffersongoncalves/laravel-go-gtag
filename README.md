![Laravel Go Gtag](banners/laravel-go-gtag.png)

# Laravel Go Gtag

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-gtag?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gtag/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-gtag/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gtag/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-gtag?style=flat-square)](LICENSE.md)

[Google tag (gtag.js)](https://developers.google.com/tag-platform/gtagjs) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-gtag](https://github.com/jeffersongoncalves/laravel-gtag). The settings live in the same `settings` rows (group `gtag`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-gtag
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import gtag "github.com/jeffersongoncalves/laravel-go-gtag"

s := gtag.Settings{}.Defaults()
s.GtagID = new("G-ABC1234")
err := settings.Save(ctx, s)

// in your layout's <head>; "" when disabled or without a valid ID
html, err := gtag.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `gtag.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `gtag_id` | `nil` | Measurement ID (`G-XXXXXXX`, `AW-...`). Anything else renders nothing. |
| `enabled` | `true` | `false` renders nothing. |
| `anonymize_ip` | `false` | Adds `anonymize_ip: true` to the config. |
| `additional_config` | `{}` | Extra `gtag('config', id, {...})` parameters. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
