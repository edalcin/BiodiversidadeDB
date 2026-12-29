package dwca

import (
	"encoding/xml"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// EmlMetadata is what the eml.xml of an archive says about the dataset.
// Phones, addresses and e-mails of the people listed are left out on purpose.
type EmlMetadata struct {
	PackageID            string
	Version              string // version of the resource in its IPT, such as "1.72"
	Title                string
	PubDate              string
	AlternateIdentifiers []string
	Creators             []string
	Contacts             []string
	Organization         string // of the first creator that has one
	Language             string
	Abstract             string
	Keywords             []string
	License              string // URL
	Rights               string
	GeographicCoverage   string
	BoundingBox          *BoundingBox // nil if absent; encloses all the areas listed
	TaxonomicCoverage    string
	TemporalCoverage     string // ISO 8601 date or interval; several separated by "; "
	UpdateFrequency      string
	Citation             string
	LogoURL              string
	MetadataCreated      string // dateStamp: when the metadata was first created
}

type BoundingBox struct{ West, East, North, South float64 }

// versionSuffix matches the version an IPT appends to the packageId, which is
// "<uuid>/v1.72" or "<resource URL>/v1.72".
var versionSuffix = regexp.MustCompile(`/v([0-9]+(?:\.[0-9]+)*)$`)

// citationVersion matches the version in a citation written by GBIF: "Title.
// Version 1.72. Publisher. Occurrence dataset <DOI> accessed via GBIF.org on
// <date>." GBIF replaces the packageId of the datasets in its downloads, so
// for them this is the only place left with the version.
var citationVersion = regexp.MustCompile(`Version ([0-9]+(?:\.[0-9]+)*)\. `)

// versionFromCitation ignores citations typed by the publisher, which often
// name an old version.
func versionFromCitation(citation string) string {
	all := citationVersion.FindAllStringSubmatch(citation, -1)
	if all == nil || !strings.Contains(citation, "accessed via GBIF.org") {
		return ""
	}
	return all[len(all)-1][1] // the title comes first and may look the same
}

func versionFromPackageID(id string) string {
	if m := versionSuffix.FindStringSubmatch(id); m != nil {
		return m[1]
	}
	return ""
}

// emlText is the plain text of an element with nested markup, one line per
// paragraph, and the first link in it.
type emlText struct{ text, url string }

func (t *emlText) UnmarshalXML(d *xml.Decoder, _ xml.StartElement) error {
	var lines []string
	var line strings.Builder
	endLine := func() {
		if s := clean(line.String()); s != "" {
			lines = append(lines, s)
		}
		line.Reset()
	}
	for depth := 1; depth > 0; {
		tok, err := d.Token()
		if err != nil {
			return err
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			depth++
			for _, a := range tok.Attr {
				if tok.Name.Local == "ulink" && a.Name.Local == "url" && t.url == "" {
					t.url = strings.TrimSpace(a.Value)
				}
			}
		case xml.EndElement:
			depth--
			if tok.Name.Local == "para" || tok.Name.Local == "title" {
				endLine()
			}
		case xml.CharData:
			line.Write(tok)
		}
	}
	endLine()
	t.text = strings.Join(lines, "\n")
	return nil
}

type emlParty struct {
	Given        []string `xml:"individualName>givenName"`
	Surname      string   `xml:"individualName>surName"`
	Organization string   `xml:"organizationName"`
	Position     string   `xml:"positionName"`
}

// name returns the person, or else the organization or position.
func (p emlParty) name() string {
	for _, s := range []string{strings.Join(p.Given, " ") + " " + p.Surname, p.Organization, p.Position} {
		if s = clean(s); s != "" {
			return s
		}
	}
	return ""
}

func partyNames(parties []emlParty) []string {
	names := make([]string, len(parties))
	for i, p := range parties {
		names[i] = p.name()
	}
	return distinct(names)
}

func parseEml(data []byte) EmlMetadata {
	var eml struct {
		PackageID string `xml:"packageId,attr"`
		Dataset   struct {
			Titles       []string   `xml:"title"`
			PubDate      string     `xml:"pubDate"`
			AlternateIDs []string   `xml:"alternateIdentifier"`
			Creators     []emlParty `xml:"creator"`
			Contacts     []emlParty `xml:"contact"`
			Language     string     `xml:"language"`
			Abstract     emlText    `xml:"abstract"`
			Keywords     []string   `xml:"keywordSet>keyword"`
			Rights       emlText    `xml:"intellectualRights"`
			Geographic   []struct {
				Description string `xml:"geographicDescription"`
				West        string `xml:"boundingCoordinates>westBoundingCoordinate"`
				East        string `xml:"boundingCoordinates>eastBoundingCoordinate"`
				North       string `xml:"boundingCoordinates>northBoundingCoordinate"`
				South       string `xml:"boundingCoordinates>southBoundingCoordinate"`
			} `xml:"coverage>geographicCoverage"`
			Taxonomic []string `xml:"coverage>taxonomicCoverage>generalTaxonomicCoverage"`
			Temporal  []struct {
				Single string `xml:"singleDateTime>calendarDate"`
				Begin  string `xml:"rangeOfDates>beginDate>calendarDate"`
				End    string `xml:"rangeOfDates>endDate>calendarDate"`
			} `xml:"coverage>temporalCoverage"`
			UpdateFrequency string `xml:"maintenance>maintenanceUpdateFrequency"`
		} `xml:"dataset"`
		GBIF struct {
			DateStamp string `xml:"dateStamp"`
			Citation  string `xml:"citation"`
			LogoURL   string `xml:"resourceLogoUrl"`
		} `xml:"additionalMetadata>metadata>gbif"`
	}
	_ = xml.Unmarshal(data, &eml)
	ds := eml.Dataset

	meta := EmlMetadata{
		PackageID:            strings.TrimSpace(eml.PackageID),
		PubDate:              strings.TrimSpace(ds.PubDate),
		AlternateIdentifiers: distinct(ds.AlternateIDs),
		Creators:             partyNames(ds.Creators),
		Contacts:             partyNames(ds.Contacts),
		Language:             clean(ds.Language),
		Abstract:             ds.Abstract.text,
		Keywords:             distinct(ds.Keywords),
		License:              ds.Rights.url,
		Rights:               ds.Rights.text,
		TaxonomicCoverage:    strings.Join(distinct(ds.Taxonomic), "; "),
		UpdateFrequency:      clean(ds.UpdateFrequency),
		Citation:             clean(eml.GBIF.Citation),
		LogoURL:              clean(eml.GBIF.LogoURL),
		MetadataCreated:      clean(eml.GBIF.DateStamp),
	}
	if meta.Version = versionFromPackageID(meta.PackageID); meta.Version == "" {
		meta.Version = versionFromCitation(meta.Citation)
	}
	for _, t := range ds.Titles { // the first is the main one; some are empty
		if meta.Title = strings.TrimSpace(t); meta.Title != "" {
			break
		}
	}
	for _, c := range ds.Creators {
		if meta.Organization = clean(c.Organization); meta.Organization != "" {
			break
		}
	}

	var places, periods []string
	for _, g := range ds.Geographic {
		places = append(places, g.Description)
		w, errW := strconv.ParseFloat(clean(g.West), 64)
		e, errE := strconv.ParseFloat(clean(g.East), 64)
		n, errN := strconv.ParseFloat(clean(g.North), 64)
		s, errS := strconv.ParseFloat(clean(g.South), 64)
		if errW != nil || errE != nil || errN != nil || errS != nil {
			continue
		}
		if b := meta.BoundingBox; b != nil {
			w, e, n, s = math.Min(w, b.West), math.Max(e, b.East), math.Max(n, b.North), math.Min(s, b.South)
		}
		meta.BoundingBox = &BoundingBox{West: w, East: e, North: n, South: s}
	}
	for _, t := range ds.Temporal {
		period := clean(t.Single)
		if begin, end := clean(t.Begin), clean(t.End); begin != "" || end != "" {
			period = begin + "/" + end
		}
		periods = append(periods, period)
	}
	meta.GeographicCoverage = strings.Join(distinct(places), "; ")
	meta.TemporalCoverage = strings.Join(distinct(periods), "; ")
	return meta
}

// clean collapses whitespace, including line breaks used to indent the XML.
func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

// distinct cleans the values and drops empty and repeated ones.
func distinct(values []string) []string {
	var out []string
	seen := map[string]bool{"": true}
	for _, v := range values {
		if v = clean(v); !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
