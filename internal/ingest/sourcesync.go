package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"biodiversidade-online/internal/dwca"
)

const (
	gbifAPI = "https://api.gbif.org/v1"

	// syncTimeout bounds each metadata request. ipt1.cria.org.br takes about
	// 25s to build its inventory.
	syncTimeout = 90 * time.Second

	// archiveTimeoutMin bounds each archive downloaded to check basisOfRecord.
	archiveTimeoutMin = 5

	syncWorkers  = 8
	gbifPageSize = 1000

	// basisSampleSize is how many core records are read to classify an archive.
	basisSampleSize = 5000
)

// inventoryHost is an IPT whose whole inventory is a source of collections.
type inventoryHost struct {
	BaseURL     string
	Repositorio string // default for new rows
}

// The order is the priority when two IPTs publish one tag: JABOT comes before
// speciesLink because both carry many of the same herbaria.
var inventoryHosts = []inventoryHost{
	{"https://ipt.sibbr.gov.br/sibbr/", "sibbr"},
	{"https://ipt.sibbr.gov.br/colecoes-cientificas/", "colecoes-cientificas"},
	{"https://ipt.jbrj.gov.br/jabot/", "jabot"},
	{"https://ipt1.cria.org.br/ipt/", "speciesLink"},
}

// refloraIPT publishes the Herbário Virtual REFLORA, which is never a source:
// its rows are removed from the CSV and its GBIF datasets are skipped.
const refloraIPT = "ipt.jbrj.gov.br/reflora/"

// repatriatedTags are tag prefixes of SiBBr resources that republish old GBIF
// and Tropicos extracts of foreign collections. The GBIF download already
// brings those records, current and with their original identifiers.
var repatriatedTags = []string{"repatriados_brasil_", "tropicos_01"}

// ignoredReason says why a resource is never a source, or returns "".
func ignoredReason(baseURL, tag string) string {
	if strings.HasPrefix(stripScheme(baseURL), refloraIPT) {
		return "REFLORA é ignorado"
	}
	for _, p := range repatriatedTags {
		if strings.HasPrefix(strings.ToLower(tag), p) {
			return "dados repatriados já vêm do GBIF"
		}
	}
	return ""
}

// ignoredGBIF lists GBIF-registered archives (URL prefixes, without scheme)
// that never become sources.
var ignoredGBIF = []string{
	refloraIPT,
	"ipt.pensoft.net/",                              // journal supplements, not collections
	"ipt.jbrj.gov.br/jbrj/archive.do?r=rb_caatinga", // subset of jbrj_rb, same occurrenceIDs
}

// candidate is one occurrence resource found in an inventory or in GBIF.
type candidate struct {
	Tag           string
	Title         string
	BaseURL       string
	Repositorio   string
	GBIFKey       string
	URLGBIF       string
	LastPublished string
	Records       int64
}

type verdict int

const (
	undetermined verdict = iota
	preserved
	notPreserved
)

// SourceChange is one row added to, removed from or moved within the CSV.
type SourceChange struct {
	Source IPTSource
	Reason string
}

// SyncOutcome is the result of SyncSources: the full resulting source list
// and what changed relative to the input.
type SyncOutcome struct {
	Sources      []IPTSource
	Added        []SourceChange
	Removed      []SourceChange
	Moved        []SourceChange // same resource, new IPT URL
	Skipped      []SourceChange // new resource not added because its tag is taken
	Undetermined []SourceChange // basisOfRecord could not be checked
	HostErrors   map[string]error
}

// SyncSources refreshes the `ocorrencias` rows from the inventories in
// inventoryHosts plus the Brazilian occurrence datasets registered in GBIF,
// keeping only resources made mostly of PRESERVED_SPECIMEN records. Curated
// Nome/Kingdom/Repositorio values are preserved. An unreachable inventory
// never removes rows; an unreachable GBIF aborts the sync with an error,
// because without it most resources cannot be classified.
func SyncSources(ctx context.Context, sources []IPTSource) (SyncOutcome, error) {
	client := &http.Client{Timeout: syncTimeout}

	var (
		wg          sync.WaitGroup
		gbif        *gbifIndex
		gbifErr     error
		inventories = make([][]candidate, len(inventoryHosts))
		hostErrs    = make([]error, len(inventoryHosts))
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		gbif, gbifErr = fetchGBIF(ctx, client, gbifAPI)
	}()
	for i, h := range inventoryHosts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inventories[i], hostErrs[i] = fetchInventory(ctx, client, h)
		}()
	}
	wg.Wait()
	if gbifErr != nil {
		return SyncOutcome{}, fmt.Errorf("GBIF: %w", gbifErr)
	}

	var found []candidate
	errs := make(map[string]error)
	for i, h := range inventoryHosts {
		if hostErrs[i] != nil {
			errs[h.BaseURL] = hostErrs[i]
			continue
		}
		found = append(found, inventories[i]...)
	}
	found = dedupeByHost(append(found, gbif.sources...), gbif.urls)

	verdicts := make([]verdict, len(found))
	sem := make(chan struct{}, syncWorkers)
	for i, c := range found {
		if v := gbif.verdict(c.GBIFKey); v != undetermined {
			verdicts[i] = v
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			verdicts[i] = classifyArchive(ctx, c)
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return SyncOutcome{}, err
	}

	out := mergeSources(sources, found, verdicts, errs)
	out.HostErrors = errs
	return out, nil
}

// mergeSources applies the classified candidates to the current rows.
// Candidates must be unique per resourceKey. The result never repeats a tag:
// the tag is the datasetID in DuckDB, so two sources sharing one would delete
// each other's records on every run.
func mergeSources(sources []IPTSource, found []candidate, verdicts []verdict, hostErrs map[string]error) SyncOutcome {
	var out SyncOutcome

	byKey := make(map[string]int, len(found))
	for i, c := range found {
		byKey[resourceKey(c.BaseURL, c.Tag)] = i
	}
	listed := make(map[string]bool) // inventories that answered
	downHost := make(map[string]bool)
	for _, h := range inventoryHosts {
		if hostErrs[h.BaseURL] != nil {
			downHost[server(h.BaseURL)] = true
		} else {
			listed[stripScheme(h.BaseURL)] = true
		}
	}

	type row struct {
		src     IPTSource
		cand    int // index in found, or -1
		dropped bool
	}
	var rows []row
	inCSV := make(map[int]bool)
	for _, s := range sources {
		if s.Tipo != "ocorrencias" {
			rows = append(rows, row{src: s, cand: -1})
			continue
		}
		if reason := ignoredReason(s.BaseURL, s.Tag); reason != "" {
			out.Removed = append(out.Removed, SourceChange{s, reason})
			continue
		}
		i, ok := byKey[resourceKey(s.BaseURL, s.Tag)]
		if !ok {
			if listed[stripScheme(s.BaseURL)] && !downHost[server(s.BaseURL)] {
				out.Removed = append(out.Removed, SourceChange{s, "não consta mais no inventário do IPT"})
				continue
			}
			rows = append(rows, row{src: s, cand: -1})
			continue
		}
		if inCSV[i] {
			out.Removed = append(out.Removed, SourceChange{s, "linha repetida"})
			continue
		}
		inCSV[i] = true
		if verdicts[i] == notPreserved {
			out.Removed = append(out.Removed, SourceChange{s, "não é PRESERVED_SPECIMEN"})
			continue
		}
		if verdicts[i] == undetermined {
			out.Undetermined = append(out.Undetermined, SourceChange{s, "mantida sem verificação"})
		}
		c := found[i]
		if stripScheme(s.BaseURL) == stripScheme(c.BaseURL) && strings.HasPrefix(s.BaseURL, "https://") {
			c.BaseURL = s.BaseURL // never downgrade to http
		}
		if s.BaseURL != c.BaseURL {
			old := s.BaseURL
			s.BaseURL = c.BaseURL
			out.Moved = append(out.Moved, SourceChange{s, "antes em " + old})
		}
		s.URLGBIF = c.URLGBIF
		rows = append(rows, row{src: s, cand: i})
	}

	// Resolve tags shared by rows of different hosts.
	owner := make(map[string]int)
	rowPriority := func(r row) int {
		if r.cand < 0 {
			// State unknown, e.g. its IPT is down: never displaced.
			return math.MaxInt
		}
		return priority(found[r.cand])
	}
	drop := func(i int, by IPTSource) {
		rows[i].dropped = true
		out.Removed = append(out.Removed, SourceChange{rows[i].src, "tag repetida, mantida a de " + by.BaseURL})
	}
	for i := range rows {
		if rows[i].src.Tipo != "ocorrencias" {
			continue
		}
		tag := strings.ToLower(rows[i].src.Tag)
		j, taken := owner[tag]
		switch {
		case !taken:
			owner[tag] = i
		case rowPriority(rows[i]) > rowPriority(rows[j]):
			drop(j, rows[i].src)
			owner[tag] = i
		default:
			drop(i, rows[j].src)
		}
	}

	// New resources, under the same priority. On a tie the existing row stays.
	newOwner := make(map[string]int)
	var order []string
	skip := func(i int, by string) {
		out.Skipped = append(out.Skipped, SourceChange{newSource(found[i]), "tag já usada por " + by})
	}
	for i, c := range found {
		if inCSV[i] || verdicts[i] == notPreserved || ignoredReason(c.BaseURL, c.Tag) != "" {
			continue
		}
		if verdicts[i] == undetermined {
			out.Undetermined = append(out.Undetermined, SourceChange{newSource(c), "não incluída"})
			continue
		}
		tag := strings.ToLower(c.Tag)
		if j, ok := owner[tag]; ok && rowPriority(rows[j]) >= priority(c) {
			skip(i, rows[j].src.BaseURL)
			continue
		}
		if j, ok := newOwner[tag]; ok {
			if priority(c) <= priority(found[j]) {
				skip(i, found[j].BaseURL)
				continue
			}
			skip(j, c.BaseURL)
		} else {
			order = append(order, tag)
		}
		newOwner[tag] = i
	}
	for _, tag := range order {
		c := found[newOwner[tag]]
		s := newSource(c)
		if j, ok := owner[tag]; ok {
			drop(j, s)
		}
		out.Added = append(out.Added, SourceChange{Source: s})
	}

	for _, r := range rows {
		if !r.dropped {
			out.Sources = append(out.Sources, r.src)
		}
	}
	for _, a := range out.Added {
		out.Sources = append(out.Sources, a.Source)
	}
	return out
}

// priority ranks publications that share a tag. An empty archive ranks last.
func priority(c candidate) int {
	if c.Records == 0 {
		return 0
	}
	for i, h := range inventoryHosts {
		if h.BaseURL == c.BaseURL {
			return 1 + len(inventoryHosts) - i
		}
	}
	return 1
}

func newSource(c candidate) IPTSource {
	return IPTSource{
		Tipo:        "ocorrencias",
		Nome:        strings.Join(strings.Fields(c.Title), " "),
		Repositorio: c.Repositorio,
		Tag:         c.Tag,
		BaseURL:     c.BaseURL,
		URLGBIF:     c.URLGBIF,
	}
}

// dedupeByHost keeps one candidate per resourceKey. SiBBr publishes the same
// resource in both sibbr and colecoes-cientificas: the most recently published
// wins. It also fills URLGBIF from the GBIF key.
func dedupeByHost(found []candidate, gbifURLs map[string]string) []candidate {
	idx := make(map[string]int, len(found))
	out := make([]candidate, 0, len(found))
	for _, c := range found {
		if u := gbifURLs[c.GBIFKey]; u != "" {
			c.URLGBIF = u
		}
		k := resourceKey(c.BaseURL, c.Tag)
		i, ok := idx[k]
		if !ok {
			idx[k] = len(out)
			out = append(out, c)
			continue
		}
		old := out[i]
		if c.LastPublished > old.LastPublished {
			out[i], old = c, out[i]
		}
		if out[i].GBIFKey == "" {
			out[i].GBIFKey, out[i].URLGBIF = old.GBIFKey, old.URLGBIF
		}
	}
	return out
}

// --- GBIF ---

type gbifIndex struct {
	urls      map[string]string // datasetKey -> registered IPT archive URL
	total     map[string]int64  // datasetKey -> indexed records
	preserved map[string]int64  // datasetKey -> PRESERVED_SPECIMEN records
	sources   []candidate
}

// verdict reports whether most indexed records of a dataset are preserved
// specimens, or undetermined if GBIF has no records for it.
func (g *gbifIndex) verdict(key string) verdict {
	total := max(g.total[key], g.preserved[key])
	switch {
	case key == "" || total == 0:
		return undetermined
	case g.preserved[key]*2 >= total:
		return preserved
	default:
		return notPreserved
	}
}

func fetchGBIF(ctx context.Context, client *http.Client, api string) (*gbifIndex, error) {
	g := &gbifIndex{urls: make(map[string]string)}
	var err error
	if g.total, err = fetchDatasetCounts(ctx, client, api, ""); err != nil {
		return nil, err
	}
	if g.preserved, err = fetchDatasetCounts(ctx, client, api, "&basisOfRecord=PRESERVED_SPECIMEN"); err != nil {
		return nil, err
	}
	if len(g.preserved) == 0 {
		return nil, errors.New("nenhum dataset com PRESERVED_SPECIMEN na resposta")
	}

	for offset := 0; ; offset += gbifPageSize {
		var page struct {
			EndOfRecords bool `json:"endOfRecords"`
			Results      []struct {
				Key       string `json:"key"`
				Title     string `json:"title"`
				Endpoints []struct {
					Type string `json:"type"`
					URL  string `json:"url"`
				} `json:"endpoints"`
			} `json:"results"`
		}
		u := fmt.Sprintf("%s/dataset?country=BR&type=OCCURRENCE&limit=%d&offset=%d", api, gbifPageSize, offset)
		if err := getJSON(ctx, client, u, &page); err != nil {
			return nil, err
		}
		for _, d := range page.Results {
			if strings.Contains(strings.ToLower(d.Title), "virtual reflora") {
				continue
			}
			for _, e := range d.Endpoints {
				base, tag, ok := splitArchiveURL(e.URL)
				if e.Type != "DWC_ARCHIVE" || !ok || isIgnoredGBIF(e.URL) {
					continue
				}
				g.urls[d.Key] = e.URL
				g.sources = append(g.sources, candidate{
					Tag: tag, Title: d.Title, BaseURL: base, Repositorio: repositorioFromURL(base),
					GBIFKey: d.Key, URLGBIF: e.URL, Records: g.total[d.Key],
				})
				break
			}
		}
		if page.EndOfRecords || len(page.Results) == 0 {
			break
		}
	}

	// Resources on an inventoried IPT come from its inventory, which knows
	// what is published now; a GBIF-only entry there is a stale registration.
	kept := g.sources[:0]
	for _, c := range g.sources {
		if !isInventoryHost(c.BaseURL) {
			kept = append(kept, c)
		}
	}
	g.sources = kept
	return g, nil
}

// fetchDatasetCounts returns the number of indexed records per dataset of
// Brazilian publishers. filter is appended to the query string.
func fetchDatasetCounts(ctx context.Context, client *http.Client, api, filter string) (map[string]int64, error) {
	counts := make(map[string]int64)
	for offset := 0; ; offset += gbifPageSize {
		var page struct {
			Facets []struct {
				Counts []struct {
					Name  string `json:"name"`
					Count int64  `json:"count"`
				} `json:"counts"`
			} `json:"facets"`
		}
		u := fmt.Sprintf("%s/occurrence/search?publishingCountry=BR&limit=0&facet=datasetKey&facetLimit=%d&facetOffset=%d%s",
			api, gbifPageSize, offset, filter)
		if err := getJSON(ctx, client, u, &page); err != nil {
			return nil, err
		}
		if len(page.Facets) == 0 {
			return counts, nil
		}
		for _, c := range page.Facets[0].Counts {
			counts[c.Name] = c.Count
		}
		if len(page.Facets[0].Counts) < gbifPageSize {
			return counts, nil
		}
	}
}

func isIgnoredGBIF(archiveURL string) bool {
	u := stripScheme(archiveURL)
	for _, p := range ignoredGBIF {
		if strings.HasPrefix(u, p) {
			return true
		}
	}
	return false
}

func isInventoryHost(baseURL string) bool {
	for _, h := range inventoryHosts {
		if stripScheme(h.BaseURL) == stripScheme(baseURL) {
			return true
		}
	}
	return false
}

// --- IPT ---

// fetchInventory returns the core=OCCURRENCE resources of an IPT, which
// leaves out sampling events (core=EVENT) and checklists.
func fetchInventory(ctx context.Context, client *http.Client, h inventoryHost) ([]candidate, error) {
	var payload struct {
		Resources []struct {
			ID                   string `json:"id"`
			Title                string `json:"title"`
			GBIFKey              string `json:"gbifKey"`
			LastPublished        string `json:"lastPublished"`
			Records              int64  `json:"records"`
			AdditionalProperties struct {
				Core string `json:"core"`
			} `json:"additionalProperties"`
		} `json:"resources"`
	}
	if err := getJSON(ctx, client, h.BaseURL+"inventory/v2/dataset?type=dwca", &payload); err != nil {
		return nil, err
	}
	// An empty inventory is a broken IPT, not a mass unpublication.
	if len(payload.Resources) == 0 {
		return nil, errors.New("inventário vazio")
	}

	var out []candidate
	for _, r := range payload.Resources {
		if r.AdditionalProperties.Core != "OCCURRENCE" || !validTag(r.ID) {
			continue
		}
		out = append(out, candidate{
			Tag: r.ID, Title: r.Title, BaseURL: h.BaseURL, Repositorio: h.Repositorio,
			GBIFKey: r.GBIFKey, LastPublished: r.LastPublished, Records: r.Records,
		})
	}
	return out, nil
}

// classifyArchive decides a resource GBIF has no records for, by sampling
// basisOfRecord in its archive. The dataset subtype declared in the EML is not
// used: it says "Specimen" for fossils and living collections too, and is
// "Observation" in some herbaria.
func classifyArchive(ctx context.Context, c candidate) verdict {
	dir, err := os.MkdirTemp("", "biodiversidade-sync-")
	if err != nil {
		return undetermined
	}
	defer os.RemoveAll(dir)

	zipPath, err := dwca.Download(ctx, IPTSource{Tag: c.Tag, BaseURL: c.BaseURL}.DwCAURL(), dir, archiveTimeoutMin)
	if err != nil {
		return undetermined
	}
	reader, err := dwca.CoreReader(zipPath)
	if err != nil {
		return undetermined
	}
	defer reader.Close()

	var total, specimens int
	for read := 0; total < basisSampleSize && read < 10*basisSampleSize; read++ {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return undetermined
		}
		basis := rec["basisOfRecord"]
		if strings.TrimSpace(basis) == "" {
			continue
		}
		total++
		if isPreservedSpecimen(basis) {
			specimens++
		}
	}
	switch {
	case total == 0:
		return undetermined
	case specimens*2 >= total:
		return preserved
	default:
		return notPreserved
	}
}

// isPreservedSpecimen accepts the spellings publishers use for
// PreservedSpecimen, including the Portuguese one.
func isPreservedSpecimen(basis string) bool {
	s := strings.NewReplacer(" ", "", "_", "", "-", "", "é", "e", "É", "e").Replace(basis)
	switch strings.ToLower(s) {
	case "preservedspecimen", "preservedspecimens", "especimepreservado", "especimespreservados":
		return true
	}
	return false
}

// --- helpers ---

func get(ctx context.Context, client *http.Client, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return resp, nil
}

func getJSON(ctx context.Context, client *http.Client, rawURL string, v any) error {
	resp, err := get(ctx, client, rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

var tagPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// validTag accepts IPT resource shortnames, except the one reserved for the
// foreign-collections download.
func validTag(tag string) bool {
	return tagPattern.MatchString(tag) && !strings.EqualFold(tag, GBIFSourceTag)
}

// splitArchiveURL splits an IPT archive URL ("https://host/ipt/archive.do?r=tag")
// into its base URL and tag. ok is false for archives not served by an IPT.
func splitArchiveURL(raw string) (base, tag string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.HasSuffix(u.Path, "/archive.do") {
		return "", "", false
	}
	// These URLs are registered by third parties.
	if (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Hostname() == "" {
		return "", "", false
	}
	tag = u.Query().Get("r")
	if !validTag(tag) {
		return "", "", false
	}
	return u.Scheme + "://" + u.Host + strings.TrimSuffix(u.Path, "archive.do"), tag, true
}

// resourceKey identifies a resource regardless of URL scheme and of moves
// between SiBBr's IPTs.
func resourceKey(baseURL, tag string) string {
	return server(baseURL) + "|" + strings.ToLower(tag)
}

// server returns the scope in which a tag names a single resource: the IPT
// itself, except for SiBBr, which moves resources between its IPTs keeping the
// tag (e.g. from /mzusp/ to /colecoes-cientificas/). At ipt.jbrj.gov.br, on the
// other hand, jabot and reflora use one tag for different resources.
func server(baseURL string) string {
	u := strings.TrimSuffix(stripScheme(baseURL), "/")
	if strings.HasPrefix(u, "ipt.sibbr.gov.br/") {
		return "ipt.sibbr.gov.br"
	}
	return u
}

func stripScheme(rawURL string) string {
	if _, rest, ok := strings.Cut(rawURL, "://"); ok {
		return rest
	}
	return rawURL
}

// repositorioFromURL derives a default Repositorio for a source found through
// GBIF: the last path segment ("https://host/refauna/" -> "refauna") or, when
// that is just "ipt", the institution in the hostname ("ipt.fiocruz.br" ->
// "fiocruz").
func repositorioFromURL(baseURL string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	if last := segs[len(segs)-1]; last != "" && last != "ipt" {
		return last
	}
	labels := strings.Split(u.Hostname(), ".")
	if len(labels) > 1 {
		return labels[1]
	}
	return u.Hostname()
}
