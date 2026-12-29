package ingest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	sibbrURL = "https://ipt.sibbr.gov.br/sibbr/"
	ccURL    = "https://ipt.sibbr.gov.br/colecoes-cientificas/"
	mzuspURL = "https://ipt.sibbr.gov.br/mzusp/"
	criaURL  = "https://ipt1.cria.org.br/ipt/"
	jabotURL = "https://ipt.jbrj.gov.br/jabot/"
	reflora  = "https://ipt.jbrj.gov.br/reflora/"
	otherURL = "https://ipt.jbrj.gov.br/jbrj/"
)

func occ(tag, base string) IPTSource {
	return IPTSource{Tipo: "ocorrencias", Nome: "curado " + tag, Kingdom: "Plantae", Tag: tag, BaseURL: base}
}

func urlsByTag(sources []IPTSource) map[string][]string {
	out := make(map[string][]string)
	for _, s := range sources {
		out[s.Tag] = append(out[s.Tag], s.BaseURL)
	}
	return out
}

func TestMergeSources(t *testing.T) {
	tests := []struct {
		name     string
		rows     []IPTSource
		found    []candidate
		verdicts []verdict
		hostErrs map[string]error
		want     map[string][]string
	}{
		{
			name:     "SiBBr move updates the URL",
			rows:     []IPTSource{occ("aves", mzuspURL)},
			found:    []candidate{{Tag: "aves", BaseURL: ccURL, Records: 5}},
			verdicts: []verdict{preserved},
			want:     map[string][]string{"aves": {ccURL}},
		},
		{
			name:     "non-specimen resources leave the CSV and are not added",
			rows:     []IPTSource{occ("obs", sibbrURL)},
			found:    []candidate{{Tag: "obs", BaseURL: sibbrURL, Records: 5}, {Tag: "obs2", BaseURL: sibbrURL, Records: 5}},
			verdicts: []verdict{notPreserved, notPreserved},
			want:     map[string][]string{},
		},
		{
			name: "unpublished rows leave, rows of IPTs without inventory stay",
			rows: []IPTSource{occ("gone", jabotURL), occ("k", otherURL)},
			want: map[string][]string{"k": {otherURL}},
		},
		{
			name:     "rows survive when an inventory of the same server is down",
			rows:     []IPTSource{occ("x", sibbrURL)},
			hostErrs: map[string]error{ccURL: errors.New("503")},
			want:     map[string][]string{"x": {sibbrURL}},
		},
		{
			name:     "rows of an IPT that is down are not displaced by another IPT",
			rows:     []IPTSource{occ("furb", jabotURL)},
			found:    []candidate{{Tag: "furb", BaseURL: criaURL, Records: 90}},
			verdicts: []verdict{preserved},
			hostErrs: map[string]error{jabotURL: errors.New("503")},
			want:     map[string][]string{"furb": {jabotURL}},
		},
		{
			name:     "https is never downgraded",
			rows:     []IPTSource{occ("x", "https://ipt.fiocruz.br/ipt/")},
			found:    []candidate{{Tag: "x", BaseURL: "http://ipt.fiocruz.br/ipt/", Records: 1}},
			verdicts: []verdict{preserved},
			want:     map[string][]string{"x": {"https://ipt.fiocruz.br/ipt/"}},
		},
		{
			name:     "undetermined keeps existing rows but adds nothing",
			rows:     []IPTSource{occ("old", jabotURL)},
			found:    []candidate{{Tag: "old", BaseURL: jabotURL}, {Tag: "new", BaseURL: jabotURL}},
			verdicts: []verdict{undetermined, undetermined},
			want:     map[string][]string{"old": {jabotURL}},
		},
		{
			name:     "a JABOT row keeps its tag against a larger speciesLink newcomer",
			rows:     []IPTSource{occ("furb", jabotURL)},
			found:    []candidate{{Tag: "furb", BaseURL: criaURL, Records: 90}, {Tag: "furb", BaseURL: jabotURL, Records: 10}},
			verdicts: []verdict{preserved, preserved},
			want:     map[string][]string{"furb": {jabotURL}},
		},
		{
			name:     "an empty existing row loses its tag",
			rows:     []IPTSource{occ("hcf", jabotURL)},
			found:    []candidate{{Tag: "hcf", BaseURL: criaURL, Records: 90}, {Tag: "hcf", BaseURL: jabotURL}},
			verdicts: []verdict{preserved, undetermined},
			want:     map[string][]string{"hcf": {criaURL}},
		},
		{
			name:     "of two existing rows with one tag JABOT stays",
			rows:     []IPTSource{occ("iac", jabotURL), occ("iac", "http://ipt1.cria.org.br/ipt/")},
			found:    []candidate{{Tag: "iac", BaseURL: jabotURL, Records: 10}, {Tag: "iac", BaseURL: criaURL, Records: 90}},
			verdicts: []verdict{preserved, preserved},
			want:     map[string][]string{"iac": {jabotURL}},
		},
		{
			name:     "REFLORA rows leave without affecting a JABOT row with the same tag",
			rows:     []IPTSource{occ("ufg", reflora), occ("k_reflora", reflora), occ("ufg", jabotURL)},
			found:    []candidate{{Tag: "ufg", BaseURL: jabotURL, Records: 10}},
			verdicts: []verdict{preserved},
			want:     map[string][]string{"ufg": {jabotURL}},
		},
		{
			name:     "repatriated extracts leave the CSV and do not come back",
			rows:     []IPTSource{occ("repatriados_brasil_ccby_01", ccURL), occ("aves", ccURL)},
			found:    []candidate{{Tag: "repatriados_brasil_ccby_01", BaseURL: ccURL, Records: 9}, {Tag: "tropicos_01", BaseURL: ccURL, Records: 9}, {Tag: "aves", BaseURL: ccURL, Records: 9}},
			verdicts: []verdict{preserved, preserved, preserved},
			want:     map[string][]string{"aves": {ccURL}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := mergeSources(tt.rows, tt.found, tt.verdicts, tt.hostErrs)
			if got := urlsByTag(out.Sources); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sources = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMergeSourcesPreservesCuration(t *testing.T) {
	taxa := IPTSource{Tipo: "taxa", Nome: "Flora", Tag: "flora", BaseURL: "https://ipt.jbrj.gov.br/jbrj/"}
	found := []candidate{{Tag: "aves", Title: "API title", BaseURL: ccURL, URLGBIF: ccURL + "archive.do?r=aves", Records: 1}}
	out := mergeSources([]IPTSource{taxa, occ("aves", mzuspURL)}, found, []verdict{preserved}, nil)

	want := occ("aves", ccURL)
	want.URLGBIF = ccURL + "archive.do?r=aves"
	if !reflect.DeepEqual(out.Sources, []IPTSource{taxa, want}) {
		t.Errorf("sources = %+v", out.Sources)
	}
}

func TestFetchGBIF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/occurrence/search" {
			counts := `{"name":"col","count":100},{"name":"obs","count":100},{"name":"mix","count":100}`
			if r.URL.Query().Get("basisOfRecord") == "PRESERVED_SPECIMEN" {
				counts = `{"name":"col","count":100},{"name":"mix","count":49}`
			}
			fmt.Fprintf(w, `{"facets":[{"counts":[%s]}]}`, counts)
			return
		}
		ds := func(key, title, u string) string {
			return fmt.Sprintf(`{"key":%q,"title":%q,"endpoints":[{"type":"EML","url":"x"},{"type":"DWC_ARCHIVE","url":%q}]}`, key, title, u)
		}
		fmt.Fprintf(w, `{"endOfRecords":true,"results":[%s]}`, strings.Join([]string{
			ds("col", "Coleção", "https://ipt.fiocruz.br/ipt/archive.do?r=col"),
			ds("inv", "Em inventário", jabotURL+"archive.do?r=inv"),
			ds("ref", "X herbarium - Herbário Virtual REFLORA", "https://ipt.example.org/archive.do?r=ref"),
			ds("pen", "Artigo", "https://ipt.pensoft.net/archive.do?r=pen"),
			ds("orf", "Órfão", "https://orphans.gbif.org/BR/orf.zip"),
		}, ","))
	}))
	defer srv.Close()

	g, err := fetchGBIF(context.Background(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.sources) != 1 || g.sources[0].Tag != "col" || g.sources[0].Repositorio != "fiocruz" {
		t.Errorf("sources = %+v, want only col", g.sources)
	}
	if g.urls["inv"] != jabotURL+"archive.do?r=inv" {
		t.Errorf("GBIF URL of an inventoried resource not recorded: %v", g.urls)
	}
	for key, want := range map[string]verdict{"col": preserved, "obs": notPreserved, "mix": notPreserved, "inv": undetermined, "": undetermined} {
		if got := g.verdict(key); got != want {
			t.Errorf("verdict(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestSplitArchiveURLRejects(t *testing.T) {
	for _, u := range []string{
		"https://x.org/ipt/archive.do", "https://x.org/ipt/archive.do?r=../a", "https://x.org/ipt/archive.do?r=a%26b",
		"https://x.org/ipt/archive.do?r=" + GBIFSourceTag, "file:///ipt/archive.do?r=a", "https://u:p@x.org/ipt/archive.do?r=a",
	} {
		if base, tag, ok := splitArchiveURL(u); ok {
			t.Errorf("%s accepted as %s, %s", u, base, tag)
		}
	}
}

func TestIPTSourcesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.csv")
	old := "tipo,nome,repositorio,kingdom,tag,url\nocorrencias,\"Aves, SP\",mzusp,Animalia,aves," + mzuspURL + "\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := LoadIPTSources(path) // CSV without the url_gbif column
	if err != nil {
		t.Fatal(err)
	}
	src[0].URLGBIF = ccURL + "archive.do?r=aves"
	if err := WriteIPTSources(path, src); err != nil {
		t.Fatal(err)
	}
	got, err := LoadIPTSources(path)
	if err != nil || !reflect.DeepEqual(got, src) {
		t.Errorf("got %+v, %v; want %+v", got, err, src)
	}
}

func TestLoadIPTSourcesRejectsMalformedRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.csv")
	csv := "tipo,nome,repositorio,kingdom,tag,url\nocorrencias,A,r,,a,u\nocorrencias,B,r\nocorrencias,C,r,,c,u\n"
	if err := os.WriteFile(path, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIPTSources(path); err == nil {
		t.Error("malformed row accepted; the next sync would drop every row after it")
	}
}
