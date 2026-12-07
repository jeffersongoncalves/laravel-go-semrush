![Laravel Go Semrush](banners/laravel-go-semrush.png)

# Laravel Go Semrush

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-semrush?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-semrush/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-semrush/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-semrush/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-semrush?style=flat-square)](LICENSE.md)

Semrush Analytics API client for [Laravel for Go](https://go.laravel.com): domain, keyword and backlink reports, parsed from Semrush's `;`-separated CSV into rows.

Go port of [jeffersongoncalves/laravel-semrush](https://github.com/jeffersongoncalves/laravel-semrush). Where the PHP package returns `[]` on failure, every report here returns an `error`: an HTTP failure or a body starting with `ERROR` (`ERROR 50 :: NOTHING FOUND`, sent with HTTP 200) is a `*semrush.APIError`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-semrush
```

```go
import semrush "github.com/jeffersongoncalves/laravel-go-semrush"

laravel.Options{
	Packages: []laravel.Package{semrush.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `SEMRUSH_API_KEY` | | |
| `SEMRUSH_DATABASE` | `us` | Default regional database |
| `SEMRUSH_BASE_URL` | `https://api.semrush.com` | |

## Usage

Every report returns `[]semrush.Row` (`map[string]string`, keyed by Semrush's column labels). `database` `""` is the configured one, `limit` 0 is Semrush's default.

```go
sr := semrush.From(r)

ranks, err := sr.DomainOverview(r, "example.com")
keywords, err := sr.DomainOrganic(r, "example.com", "br", 50)
rivals, err := sr.DomainCompetitors(r, "example.com", "", 10)

overview, err := sr.KeywordOverview(r, "laravel", "")
related, err := sr.RelatedKeywords(r, "laravel", "", 20)
kd, err := sr.KeywordDifficulty(r, "laravel", "") // kd[0]["Keyword Difficulty Index"]

summary, err := sr.BacklinksOverview(r, "example.com", semrush.RootDomain)
links, err := sr.Backlinks(r, "https://example.com/post", semrush.URL, 100)

// Any other report
rows, err := sr.Get(r, url.Values{"type": {"domain_adwords"}, "domain": {"example.com"}, "database": {"us"}})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
