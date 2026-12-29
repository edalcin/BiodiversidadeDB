package dwca

import (
	"reflect"
	"testing"
)

func TestVersionFromPackageID(t *testing.T) {
	for id, want := range map[string]string{
		"aacd816d-662c-49d2-ad1a-97e66e2a2908/v393.434":       "393.434",
		"https://ipt.jbrj.gov.br/jabot/resource?id=afr/v1.10": "1.10",
		"aacd816d-662c-49d2-ad1a-97e66e2a2908":                "",
		"https://example.org/v2/resource":                     "",
		"":                                                    "",
	} {
		if got := versionFromPackageID(id); got != want {
			t.Errorf("versionFromPackageID(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestParseEml(t *testing.T) {
	got := parseEml([]byte(`<eml:eml xmlns:eml="https://eml.ecoinformatics.org/eml-2.2.0" packageId="https://x.org/resource?id=afr/v1.72">
  <dataset>
    <alternateIdentifier>https://x.org/resource?r=afr</alternateIdentifier>
    <title>Herbário AFR</title>
    <creator>
      <individualName><givenName>Ana</givenName><surName>Souza</surName></individualName>
      <organizationName>Jardim</organizationName>
      <electronicMailAddress>ana@example.org</electronicMailAddress>
    </creator>
    <creator><organizationName>Outra</organizationName></creator>
    <pubDate>
      2026-12-01
    </pubDate>
    <language>por</language>
    <abstract><para>Um
      <emphasis>dois</emphasis>.</para><para>Três.</para></abstract>
    <keywordSet><keyword>Occurrence</keyword></keywordSet>
    <keywordSet><keyword>Specimen</keyword></keywordSet>
    <keywordSet><keyword>Occurrence</keyword></keywordSet>
    <intellectualRights><para>Under a <ulink url="http://cc.org/by"><citetitle>CC-BY 4.0</citetitle></ulink>.</para></intellectualRights>
    <coverage>
      <geographicCoverage><geographicDescription>A</geographicDescription><boundingCoordinates>
        <westBoundingCoordinate>-47</westBoundingCoordinate><eastBoundingCoordinate>-45</eastBoundingCoordinate>
        <northBoundingCoordinate>-21</northBoundingCoordinate><southBoundingCoordinate>-23</southBoundingCoordinate></boundingCoordinates></geographicCoverage>
      <geographicCoverage><geographicDescription>B</geographicDescription><boundingCoordinates>
        <westBoundingCoordinate>-50</westBoundingCoordinate><eastBoundingCoordinate>-46</eastBoundingCoordinate>
        <northBoundingCoordinate>-10</northBoundingCoordinate><southBoundingCoordinate>-22</southBoundingCoordinate></boundingCoordinates></geographicCoverage>
      <temporalCoverage><rangeOfDates><beginDate><calendarDate>1900-01-01</calendarDate></beginDate><endDate><calendarDate>2020-01-01</calendarDate></endDate></rangeOfDates></temporalCoverage>
    </coverage>
    <contact><positionName>Curador</positionName></contact>
  </dataset>
  <additionalMetadata><metadata><gbif>
    <dateStamp>2021-07-07T23:19:07.633-03:00</dateStamp>
    <citation>Souza A (2026).</citation>
    <resourceLogoUrl>http://x.org/logo.png</resourceLogoUrl>
  </gbif></metadata></additionalMetadata>
</eml:eml>`))
	want := EmlMetadata{
		PackageID:            "https://x.org/resource?id=afr/v1.72",
		Version:              "1.72",
		Title:                "Herbário AFR",
		PubDate:              "2026-12-01",
		AlternateIdentifiers: []string{"https://x.org/resource?r=afr"},
		Creators:             []string{"Ana Souza", "Outra"},
		Contacts:             []string{"Curador"},
		Organization:         "Jardim",
		Language:             "por",
		Abstract:             "Um dois.\nTrês.",
		Keywords:             []string{"Occurrence", "Specimen"},
		License:              "http://cc.org/by",
		Rights:               "Under a CC-BY 4.0.",
		GeographicCoverage:   "A; B",
		BoundingBox:          &BoundingBox{West: -50, East: -45, North: -10, South: -23},
		TemporalCoverage:     "1900-01-01/2020-01-01",
		Citation:             "Souza A (2026).",
		LogoURL:              "http://x.org/logo.png",
		MetadataCreated:      "2021-07-07T23:19:07.633-03:00",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseEml:\n got %+v\nwant %+v", got, want)
	}
}

func TestParseEml_NoVersion(t *testing.T) {
	// Neither dateStamp, nor resourceLogoUrl, nor a citation typed by the
	// publisher must ever be taken for the version.
	got := parseEml([]byte(`<eml packageId="abc"><additionalMetadata><metadata><gbif><dateStamp>2014-04-16</dateStamp><resourceLogoUrl>http://x.org/l.png</resourceLogoUrl><citation>Ana (2020). Fungi. Version 1.1. JBRJ. Dataset.</citation></gbif></metadata></additionalMetadata></eml>`))
	if got.Version != "" {
		t.Errorf("Version = %q, want empty", got.Version)
	}
}

func TestParseEml_GBIFDownload(t *testing.T) {
	got := parseEml([]byte(`<eml packageId="7e34ea34-f762-11e1-a439-00145eb45e9a"><dataset><title>Fungi</title><title></title></dataset>
	<additionalMetadata><metadata><gbif><citation>Foote A (2026). Fungi. Version 2. Version 1.54. University of Oslo. Occurrence dataset https://doi.org/10.15468/x accessed via GBIF.org on 2026-12-29.</citation></gbif></metadata></additionalMetadata></eml>`))
	if got.Version != "1.54" || got.Title != "Fungi" {
		t.Errorf("Version, Title = %q, %q; want 1.54, Fungi", got.Version, got.Title)
	}
}
