package semrush_test

import (
	"errors"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	semrush "github.com/jeffersongoncalves/laravel-go-semrush"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{semrush.New()}},
		laraveltest.Env(map[string]string{"SEMRUSH_API_KEY": "k"}))
	return client, httpclienttest.New(client)
}

func TestParsesEscapedCSV(t *testing.T) {
	rows := semrush.ParseCSV("\"Keyword\";\"Search Volume\"\r\n\"say \"\"hi\"\";x\";\"880\"\n\n\"solo\"\n")
	if len(rows) != 2 || rows[0]["Keyword"] != `say "hi";x` || rows[0]["Search Volume"] != "880" {
		t.Fatalf("rows = %v", rows)
	}
	if v, ok := rows[1]["Search Volume"]; !ok || v != "" {
		t.Errorf("missing cells should be empty: %v", rows[1])
	}
	if rows := semrush.ParseCSV(`"a \"b\""` + "\n" + `"x \"y\""`); rows[0][`a "b"`] != `x "y"` {
		t.Errorf("backslash escapes = %v", rows)
	}
	if rows := semrush.ParseCSV("Keyword\n"); len(rows) != 0 {
		t.Errorf("header only = %v", rows)
	}
}

func TestRunsReports(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.Text("\"Keyword\";\"Keyword Difficulty Index\"\n\"rust\";\"72\""))
	ctx := client.Context()
	sr := semrush.From(ctx)
	rows, err := sr.KeywordDifficulty(ctx, "rust", "")
	if err != nil || rows[0]["Keyword Difficulty Index"] != "72" {
		t.Fatalf("rows = %v, %v", rows, err)
	}
	if _, err := sr.Backlinks(ctx, "example.com", semrush.URL, 5); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	for _, want := range []string{"https://api.semrush.com/?", "phrase=rust", "database=us", "type=phrase_kdi", "export_columns=Ph%2CKd", "key=k", "export_escape=1"} {
		if !strings.Contains(sent[0].URL, want) {
			t.Errorf("kdi url %s lacks %s", sent[0].URL, want)
		}
	}
	if !strings.Contains(sent[1].URL, "target_type=url") || !strings.Contains(sent[1].URL, "display_limit=5") {
		t.Errorf("backlinks = %s", sent[1].URL)
	}
}

func TestErrorBodiesFail(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.Text("ERROR 50 :: NOTHING FOUND"))
	ctx := client.Context()
	var api *semrush.APIError
	if _, err := semrush.From(ctx).DomainOverview(ctx, "nope.test"); !errors.As(err, &api) ||
		api.Status != 200 || api.Message != "ERROR 50 :: NOTHING FOUND" {
		t.Errorf("overview = %v", err)
	}
}
