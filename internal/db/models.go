package db

type User struct {
	ID                 string `json:"id"`
	Username           string `json:"username"`
	DisplayName        string `json:"displayName"`
	PasswordHash       string `json:"-"`
	IsAdmin            bool   `json:"isAdmin"`
	Role               string `json:"role"`
	IsActive           bool   `json:"isActive"`
	CanStream          bool   `json:"canStream"`
	CanManagePlaylists bool   `json:"canManagePlaylists"`
	CanDownload        bool   `json:"canDownload"`
	TOTPEnabled        bool   `json:"totpEnabled"`
	TOTPSecret         string `json:"-"`
	TOTPPendingSecret  string `json:"-"`
	TOTPRecoveryHashes string `json:"-"`
	TOTPLastStep       int64  `json:"-"`
	TokenVersion       int    `json:"-"`
	LastLoginAt        int64  `json:"lastLoginAt"`
	CreatedAt          int64  `json:"createdAt"`
}

type Artist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SortName   string `json:"sortName"`
	MBID       string `json:"mbid,omitempty"`
	Bio        string `json:"bio,omitempty"`
	ArtworkID  string `json:"artworkId"`
	AlbumCount int    `json:"albumCount"`
	TrackCount int    `json:"trackCount"`
	EnrichedAt int64  `json:"-"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
}

type Album struct {
	ID            string  `json:"id"`
	ArtistID      string  `json:"artistId"`
	ArtistName    string  `json:"artistName"`
	Title         string  `json:"title"`
	SortTitle     string  `json:"sortTitle"`
	Year          int     `json:"year"`
	Genre         string  `json:"genre"`
	MBID          string  `json:"mbid,omitempty"`
	ArtworkID     string  `json:"artworkId"`
	DominantColor string  `json:"dominantColor"`
	TrackCount    int     `json:"trackCount"`
	TotalDuration float64 `json:"totalDuration"`
	EnrichedAt    int64   `json:"-"`
	CreatedAt     int64   `json:"createdAt"`
	UpdatedAt     int64   `json:"updatedAt"`
}

type Track struct {
	ID            string  `json:"id"`
	AlbumID       string  `json:"albumId"`
	AlbumTitle    string  `json:"albumTitle"`
	ArtistID      string  `json:"artistId"`
	ArtistName    string  `json:"artistName"`
	AlbumArtist   string  `json:"albumArtist"`
	Title         string  `json:"title"`
	TrackNumber   int     `json:"trackNumber"`
	DiscNumber    int     `json:"discNumber"`
	DurationSec   float64 `json:"duration"`
	Year          int     `json:"year"`
	Genre         string  `json:"genre"`
	FilePath      string  `json:"-"`
	SourceID      string  `json:"sourceId,omitempty"`
	FileSize      int64   `json:"fileSize"`
	FileMtime     int64   `json:"-"`
	Format        string  `json:"format"`
	Codec         string  `json:"codec"`
	Bitrate       int     `json:"bitrate"`
	SampleRate    int     `json:"sampleRate"`
	BitDepth      int     `json:"bitDepth"`
	Channels      int     `json:"channels"`
	ArtworkID     string  `json:"artworkId"`
	DominantColor string  `json:"dominantColor"`
	Lyrics        string  `json:"lyrics,omitempty"`
	PlayCount     int     `json:"playCount"`
	LastPlayedAt  int64   `json:"lastPlayedAt"`
	Liked         bool    `json:"liked"`
	CreatedAt     int64   `json:"createdAt"`
	UpdatedAt     int64   `json:"updatedAt"`
}

type Playlist struct {
	ID            string   `json:"id"`
	UserID        string   `json:"userId"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	ArtworkID     string   `json:"artworkId"`
	CoverArtIDs   []string `json:"coverArtIds"`
	TrackCount    int      `json:"trackCount"`
	TotalDuration float64  `json:"totalDuration"`
	CreatedAt     int64    `json:"createdAt"`
	UpdatedAt     int64    `json:"updatedAt"`
}

type LibraryStats struct {
	Tracks        int     `json:"tracks"`
	Albums        int     `json:"albums"`
	Artists       int     `json:"artists"`
	Playlists     int     `json:"playlists"`
	TotalDuration float64 `json:"totalDuration"`
	TotalBytes    int64   `json:"totalBytes"`
	Genres        int     `json:"genres"`
}

type GenreSummary struct {
	Name       string `json:"name"`
	TrackCount int    `json:"trackCount"`
	AlbumCount int    `json:"albumCount"`
	ArtworkID  string `json:"artworkId"`
}

type SearchResults struct {
	Tracks    []Track    `json:"tracks"`
	Albums    []Album    `json:"albums"`
	Artists   []Artist   `json:"artists"`
	Playlists []Playlist `json:"playlists"`
}

type MusicSource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`     // "smb" or "local"
	SyncMode    string `json:"syncMode"` // "stream" or "mirror"
	LocalPath   string `json:"localPath"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Share       string `json:"share"`
	Subpath     string `json:"subpath"`
	Username    string `json:"username"`
	PasswordEnc string `json:"-"`
	HasPassword bool   `json:"hasPassword"`
	Domain      string `json:"domain"`
	Enabled     bool   `json:"enabled"`
	LastSyncAt  int64  `json:"lastSyncAt"`
	LastError   string `json:"lastError"`
	TrackCount  int    `json:"trackCount"`
	CreatedAt   int64  `json:"createdAt"`
}
