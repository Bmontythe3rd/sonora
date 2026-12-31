package db

import (
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func insertSplitTrack(t *testing.T, d *DB, albumArtist, trackArtist, albumTitle string, year, disc, trackNum int, artID, filePath, sourceID string) string {
	t.Helper()
	albumArtistID, err := d.UpsertArtist(albumArtist)
	if err != nil {
		t.Fatalf("upsert album artist: %v", err)
	}
	trackArtistID, err := d.UpsertArtist(trackArtist)
	if err != nil {
		t.Fatalf("upsert track artist: %v", err)
	}
	albumID, err := d.UpsertAlbum(albumArtistID, albumTitle, year, "Soundtrack", artID, "#AA2211")
	if err != nil {
		t.Fatalf("upsert album: %v", err)
	}
	tr := &Track{
		AlbumID:     albumID,
		ArtistID:    trackArtistID,
		AlbumArtist: albumArtist,
		Title:       "Track " + trackArtist,
		TrackNumber: trackNum,
		DiscNumber:  disc,
		DurationSec: 210,
		Year:        year,
		Genre:       "Soundtrack",
		FilePath:    filePath,
		SourceID:    sourceID,
		Format:      "mp3",
		Codec:       "mp3",
		ArtworkID:   artID,
	}
	if err := d.UpsertTrack(tr); err != nil {
		t.Fatalf("upsert track: %v", err)
	}
	return tr.ID
}

func TestConsolidateSplitAlbums_SoundtrackSameFolderAndDifferentFolders(t *testing.T) {
	d := openTestDB(t)

	// Case 1: "Red Planet" soundtrack in one SMB folder, each track split by artist
	tr1 := insertSplitTrack(t, d, "Different Gear vs. The Police", "Different Gear vs. The Police", "Red Planet", 2000, 1, 1, "art-red-planet", "smb://nas1/Soundtracks/Red Planet/01 - When The World Is Running Down.mp3", "nas1")
	insertSplitTrack(t, d, "Strange Cargo", "Strange Cargo", "Red Planet", 2000, 1, 5, "art-red-planet", "smb://nas1/Soundtracks/Red Planet/05 - Million Town.mp3", "nas1")
	insertSplitTrack(t, d, "Melissa R. Kaplan and Graeme Revell", "Melissa R. Kaplan and Graeme Revell", "Red Planet", 2000, 1, 9, "art-red-planet", "smb://nas1/Soundtracks/Red Planet/09 - Dante's Eternal Flame.mp3", "nas1")
	insertSplitTrack(t, d, "Emma Shapplin", "Emma Shapplin", "Red Planet", 2000, 1, 11, "art-red-planet", "smb://nas1/Soundtracks/Red Planet/11 - Fifth Heaven.mp3", "nas1")

	// Case 2: "The Cable Guy" soundtrack split across per-artist folders (like iTunes layout), sharing cover art hash
	insertSplitTrack(t, d, "Ruby", "Ruby", "The Cable Guy: Original Motion Picture Soundtrack", 1996, 1, 1, "art-cable-guy", "smb://nas1/Ruby/The Cable Guy/01 - Paraffin.mp3", "nas1")
	insertSplitTrack(t, d, "Toadies", "Toadies", "The Cable Guy: Original Motion Picture Soundtrack", 1996, 1, 2, "art-cable-guy", "smb://nas1/Toadies/The Cable Guy/02 - Unattractive.mp3", "nas1")
	insertSplitTrack(t, d, "Jim Carrey", "Jim Carrey", "The Cable Guy: Original Motion Picture Soundtrack", 1996, 1, 3, "art-cable-guy", "smb://nas1/Jim Carrey/The Cable Guy/03 - Somebody to Love.mp3", "nas1")
	insertSplitTrack(t, d, "Silverchair", "Silverchair", "The Cable Guy: Original Motion Picture Soundtrack", 1996, 1, 4, "art-cable-guy", "smb://nas1/Silverchair/The Cable Guy/04 - Blind.mp3", "nas1")

	// Case 3: Multi-disc soundtrack in CD1/CD2 subfolders without embedded artwork
	// (even when disc_number tag is missing on CD2 so both tracks default to disc=1, track=1)
	insertSplitTrack(t, d, "Artist Alpha", "Artist Alpha", "Matrix Reloaded OST", 2003, 1, 1, "", "smb://nas1/Soundtracks/Matrix Reloaded/CD1/01.flac", "nas1")
	insertSplitTrack(t, d, "Artist Beta", "Artist Beta", "Matrix Reloaded OST", 2003, 1, 1, "", "smb://nas1/Soundtracks/Matrix Reloaded/CD2/01.flac", "nas1")

	// Case 4: Two genuinely DIFFERENT albums with the same title ("Greatest Hits")
	insertSplitTrack(t, d, "Queen", "Queen", "Greatest Hits", 1981, 1, 1, "art-queen", "smb://nas1/Queen/Greatest Hits/01 - Bohemian Rhapsody.flac", "nas1")
	insertSplitTrack(t, d, "Queen", "Queen", "Greatest Hits", 1981, 1, 2, "art-queen", "smb://nas1/Queen/Greatest Hits/02 - Another One Bites the Dust.flac", "nas1")
	insertSplitTrack(t, d, "Elton John", "Elton John", "Greatest Hits", 1974, 1, 1, "art-elton", "smb://nas1/Elton John/Greatest Hits/01 - Your Song.flac", "nas1")
	insertSplitTrack(t, d, "Elton John", "Elton John", "Greatest Hits", 1974, 1, 2, "art-elton", "smb://nas1/Elton John/Greatest Hits/02 - Daniel.flac", "nas1")

	// Case 5: Single-composer score with one guest collaboration track in the same folder
	insertSplitTrack(t, d, "Hans Zimmer", "Hans Zimmer", "Interstellar", 2014, 1, 1, "art-interstellar", "/music/Hans Zimmer/Interstellar/01 - Dreaming of the Crash.flac", "")
	insertSplitTrack(t, d, "Hans Zimmer", "Hans Zimmer", "Interstellar", 2014, 1, 2, "art-interstellar", "/music/Hans Zimmer/Interstellar/02 - Cornfield Chase.flac", "")
	insertSplitTrack(t, d, "Hans Zimmer", "Hans Zimmer", "Interstellar", 2014, 1, 3, "art-interstellar", "/music/Hans Zimmer/Interstellar/03 - Dust.flac", "")
	insertSplitTrack(t, d, "Hans Zimmer & Richard Harvey", "Hans Zimmer & Richard Harvey", "Interstellar", 2014, 1, 4, "art-interstellar", "/music/Hans Zimmer/Interstellar/04 - Stay.flac", "")

	// Create a user & like tr1 to verify likes survive consolidation
	u, err := d.CreateUser("tester", "Tester", "hash", true)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := d.ToggleLike(u.ID, tr1); err != nil {
		t.Fatalf("toggle like: %v", err)
	}

	merged, err := d.ConsolidateSplitAlbums()
	if err != nil {
		t.Fatalf("consolidate split albums: %v", err)
	}
	if merged == 0 {
		t.Fatalf("expected split albums to be consolidated, got 0")
	}

	albums, err := d.ListAlbums(100, 0, "title", "")
	if err != nil {
		t.Fatalf("list albums: %v", err)
	}

	// Expected 6 albums total:
	// 1. Greatest Hits (Queen)
	// 2. Greatest Hits (Elton John)
	// 3. Interstellar (Hans Zimmer, 4 tracks)
	// 4. Matrix Reloaded OST (Various Artists, 2 tracks)
	// 5. Red Planet (Various Artists, 4 tracks)
	// 6. The Cable Guy: Original Motion Picture Soundtrack (Various Artists, 4 tracks)
	if len(albums) != 6 {
		for _, a := range albums {
			t.Logf("album: %q | artist=%q | tracks=%d", a.Title, a.ArtistName, a.TrackCount)
		}
		t.Fatalf("expected 6 consolidated albums, got %d", len(albums))
	}

	byKey := make(map[string]Album)
	for _, a := range albums {
		byKey[a.Title+"|"+a.ArtistName] = a
	}

	check := func(title, artist string, wantTracks int) Album {
		t.Helper()
		a, ok := byKey[title+"|"+artist]
		if !ok {
			t.Fatalf("missing expected album %q by %q", title, artist)
		}
		if a.TrackCount != wantTracks {
			t.Fatalf("album %q by %q: got %d tracks, want %d", title, artist, a.TrackCount, wantTracks)
		}
		return a
	}

	redPlanet := check("Red Planet", VariousArtistsName, 4)
	check("The Cable Guy: Original Motion Picture Soundtrack", VariousArtistsName, 4)
	check("Matrix Reloaded OST", VariousArtistsName, 2)
	check("Interstellar", "Hans Zimmer", 4)
	check("Greatest Hits", "Queen", 2)
	check("Greatest Hits", "Elton John", 2)

	// Verify individual track artists & liked status are preserved inside Red Planet
	_, tracks, err := d.GetAlbumWithTracks(u.ID, redPlanet.ID)
	if err != nil {
		t.Fatalf("get red planet tracks: %v", err)
	}
	if len(tracks) != 4 {
		t.Fatalf("expected 4 tracks in Red Planet, got %d", len(tracks))
	}
	if tracks[0].ArtistName != "Different Gear vs. The Police" || !tracks[0].Liked {
		t.Fatalf("expected first track artist and like preserved, got artist=%q liked=%v", tracks[0].ArtistName, tracks[0].Liked)
	}
	if tracks[2].ArtistName != "Melissa R. Kaplan and Graeme Revell" {
		t.Fatalf("expected individual track artist preserved, got %q", tracks[2].ArtistName)
	}

	// Running consolidation again should be idempotent (0 merges)
	mergedAgain, err := d.ConsolidateSplitAlbums()
	if err != nil {
		t.Fatalf("second consolidate call: %v", err)
	}
	if mergedAgain != 0 {
		t.Fatalf("expected idempotent 0 merges on second run, got %d", mergedAgain)
	}
}
