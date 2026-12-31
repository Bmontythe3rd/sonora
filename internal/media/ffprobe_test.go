package media

import "testing"

func TestNormalizeAlbumArtist(t *testing.T) {
	cases := map[string]string{
		"Various Artists": "Various Artists",
		"various artists": "Various Artists",
		"Various":         "Various Artists",
		"VA":              "Various Artists",
		"V.A.":            "Various Artists",
		"v/a":             "Various Artists",
		"Hans Zimmer":     "Hans Zimmer",
		"":                "",
	}
	for in, want := range cases {
		if got := normalizeAlbumArtist(in); got != want {
			t.Errorf("normalizeAlbumArtist(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseBoolTag(t *testing.T) {
	for _, truthy := range []string{"1", "true", "TRUE", "yes", "Yes"} {
		if !parseBoolTag(truthy) {
			t.Errorf("parseBoolTag(%q) = false, want true", truthy)
		}
	}
	for _, falsy := range []string{"", "0", "false", "no"} {
		if parseBoolTag(falsy) {
			t.Errorf("parseBoolTag(%q) = true, want false", falsy)
		}
	}
}

func TestApplyPathHeuristics_VariousArtistsContainer(t *testing.T) {
	pt := &ProbedTrack{
		Title:  "Paraffin",
		Artist: "Ruby",
		Album:  "The Cable Guy",
	}
	applyPathHeuristics(pt, "/music/Various Artists/The Cable Guy/01 - Paraffin.mp3", "/music")
	if pt.AlbumArtist != "Various Artists" {
		t.Fatalf("expected AlbumArtist 'Various Artists' from container folder, got %q", pt.AlbumArtist)
	}
	if pt.Artist != "Ruby" {
		t.Fatalf("expected track Artist 'Ruby' preserved, got %q", pt.Artist)
	}
}

func TestIsDiscFolder(t *testing.T) {
	for _, yes := range []string{"CD1", "CD 2", "Disc 1", "disc_02", "Disk-3"} {
		if !isDiscFolder(yes) {
			t.Errorf("isDiscFolder(%q) = false, want true", yes)
		}
	}
	for _, no := range []string{"Discovery", "Disclosure", "Discography", "CDs", "Albums"} {
		if isDiscFolder(no) {
			t.Errorf("isDiscFolder(%q) = true, want false", no)
		}
	}
}
