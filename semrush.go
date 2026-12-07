// Package semrush is a Semrush Analytics API client for Laravel for Go: domain, keyword and
// backlink reports, parsed from Semrush's ;-separated CSV into rows.
package semrush

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// APIError is a Semrush error: an HTTP failure, or a body starting with ERROR
// ("ERROR 50 :: NOTHING FOUND", which Semrush sends with HTTP 200).
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return "semrush: " + e.Message }

// Row is one report row: column name as Semrush labels it (Keyword...) to value.
type Row = map[string]string

// Target is a backlink target type.
type Target string

// Backlink target types.
const (
	RootDomain Target = "root_domain"
	Domain     Target = "domain"
	URL        Target = "url"
)

// splitLine splits one ;-separated line. Handles "quoted" fields with "" and \" escapes.
func splitLine(line string) []string {
	fields := []string{""}
	quoted := false
	r := []rune(line)
	for i := 0; i < len(r); i++ {
		c := r[i]
		last := len(fields) - 1
		switch {
		case quoted && (c == '"' || c == '\\') && i+1 < len(r) && r[i+1] == '"':
			fields[last] += `"`
			i++
		case c == '"':
			quoted = !quoted
		case c == ';' && !quoted:
			fields = append(fields, "")
		default:
			fields[last] += string(c)
		}
	}
	return fields
}

// ParseCSV turns a header line plus rows into one map per row. Fewer than two lines: no rows.
func ParseCSV(body string) []Row {
	var lines []string
	for _, line := range strings.Split(body, "\n") {
		if line = strings.TrimRight(line, "\r"); strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) < 2 {
		return nil
	}
	headers := splitLine(lines[0])
	rows := make([]Row, 0, len(lines)-1)
	for _, line := range lines[1:] {
		values := splitLine(line)
		row := Row{}
		for i, header := range headers {
			row[header] = ""
			if i < len(values) {
				row[header] = values[i]
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// Config holds the package settings.
type Config struct {
	Key      string // SEMRUSH_API_KEY
	Database string // SEMRUSH_DATABASE, default regional database, default us
	BaseURL  string // SEMRUSH_BASE_URL, default https://api.semrush.com
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Database: "us", BaseURL: "https://api.semrush.com"} }

// Semrush is the Semrush Analytics API client.
type Semrush struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Semrush {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Semrush{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Semrush { return &Semrush{config: cfg} }

// Register reads SEMRUSH_*.
func (s *Semrush) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Key = env.String("SEMRUSH_API_KEY", "")
	cfg.Database = env.String("SEMRUSH_DATABASE", cfg.Database)
	cfg.BaseURL = env.String("SEMRUSH_BASE_URL", cfg.BaseURL)
	for _, c := range s.configure {
		c(&cfg)
	}
	s.config = cfg
	app.Services(s)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Semrush { return laravel.ServicesOf[*Semrush](ctx) }

// Get runs any report. query holds type, export_columns and the report's own params; key and
// export_escape are added.
func (s *Semrush) Get(ctx context.Context, query url.Values) ([]Row, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	q.Set("key", s.config.Key)
	q.Set("export_escape", "1")
	res, err := httpclient.BaseURL(strings.TrimRight(s.config.BaseURL, "/")).Query(q).Get(ctx, "/")
	if err != nil {
		return nil, err
	}
	body := strings.TrimSpace(string(res.Body))
	if res.Failed() || strings.HasPrefix(body, "ERROR") {
		if body == "" {
			body = fmt.Sprintf("Semrush API error (HTTP %d).", res.Status)
		}
		return nil, &APIError{Status: res.Status, Message: body}
	}
	return ParseCSV(body), nil
}

func (s *Semrush) report(ctx context.Context, kind string, query url.Values, columns string, limit int) ([]Row, error) {
	query.Set("type", kind)
	query.Set("export_columns", columns)
	if limit > 0 {
		query.Set("display_limit", strconv.Itoa(limit))
	}
	return s.Get(ctx, query)
}

func (s *Semrush) db(database string) string {
	if database == "" {
		return s.config.Database
	}
	return database
}

// DomainOverview returns a domain's rank in every database.
func (s *Semrush) DomainOverview(ctx context.Context, domain string) ([]Row, error) {
	return s.report(ctx, "domain_ranks", url.Values{"domain": {domain}}, "Db,Dn,Rk,Or,Ot,Oc,Ad,At,Ac", 0)
}

// DomainOrganic returns the organic keywords a domain ranks for. database "" = the configured
// one; limit 0 = Semrush's default.
func (s *Semrush) DomainOrganic(ctx context.Context, domain, database string, limit int) ([]Row, error) {
	return s.report(ctx, "domain_organic", url.Values{"domain": {domain}, "database": {s.db(database)}},
		"Ph,Po,Pp,Pd,Nq,Cp,Ur,Tr,Tc,Co,Nr", limit)
}

// DomainCompetitors returns a domain's organic competitors.
func (s *Semrush) DomainCompetitors(ctx context.Context, domain, database string, limit int) ([]Row, error) {
	return s.report(ctx, "domain_organic_organic", url.Values{"domain": {domain}, "database": {s.db(database)}},
		"Dn,Cr,Np,Or,Ot,Oc,Ad", limit)
}

// KeywordOverview returns the volume, CPC, competition and results of one phrase.
func (s *Semrush) KeywordOverview(ctx context.Context, phrase, database string) ([]Row, error) {
	return s.report(ctx, "phrase_all", url.Values{"phrase": {phrase}, "database": {s.db(database)}}, "Ph,Nq,Cp,Co,Nr", 0)
}

// RelatedKeywords returns phrases related to one phrase.
func (s *Semrush) RelatedKeywords(ctx context.Context, phrase, database string, limit int) ([]Row, error) {
	return s.report(ctx, "phrase_related", url.Values{"phrase": {phrase}, "database": {s.db(database)}}, "Ph,Nq,Cp,Co,Nr,Td", limit)
}

// KeywordDifficulty returns a phrase's keyword difficulty (0-100).
func (s *Semrush) KeywordDifficulty(ctx context.Context, phrase, database string) ([]Row, error) {
	return s.report(ctx, "phrase_kdi", url.Values{"phrase": {phrase}, "database": {s.db(database)}}, "Ph,Kd", 0)
}

// BacklinksOverview returns a target's backlink summary.
func (s *Semrush) BacklinksOverview(ctx context.Context, target string, targetType Target) ([]Row, error) {
	return s.Get(ctx, url.Values{"type": {"backlinks_overview"}, "target": {target}, "target_type": {string(targetType)}})
}

// Backlinks lists a target's backlinks.
func (s *Semrush) Backlinks(ctx context.Context, target string, targetType Target, limit int) ([]Row, error) {
	return s.report(ctx, "backlinks", url.Values{"target": {target}, "target_type": {string(targetType)}},
		"source_url,source_title,target_url,anchor", limit)
}
