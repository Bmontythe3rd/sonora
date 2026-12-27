package com.sonora.music.data

import kotlinx.serialization.Serializable

@Serializable
data class LoginRequest(
    val username: String,
    val password: String
)

@Serializable
data class Verify2FARequest(
    val challengeToken: String,
    val code: String
)

@Serializable
data class UserDto(
    val id: String = "",
    val username: String = "",
    val displayName: String = "",
    val isAdmin: Boolean = false,
    val role: String = "listener",
    val totpEnabled: Boolean = false
)

@Serializable
data class AuthResponse(
    val token: String = "",
    val user: UserDto = UserDto(),
    val requires2FA: Boolean = false,
    val challengeToken: String = ""
)

@Serializable
data class ArtistDto(
    val id: String = "",
    val name: String = "",
    val artworkId: String = "",
    val albumCount: Int = 0,
    val trackCount: Int = 0
)

@Serializable
data class AlbumDto(
    val id: String = "",
    val artistId: String = "",
    val artistName: String = "",
    val title: String = "",
    val year: Int = 0,
    val genre: String = "",
    val artworkId: String = "",
    val dominantColor: String = "#1DB954",
    val trackCount: Int = 0,
    val totalDuration: Double = 0.0
)

@Serializable
data class TrackDto(
    val id: String = "",
    val albumId: String = "",
    val albumTitle: String = "",
    val artistId: String = "",
    val artistName: String = "",
    val title: String = "",
    val trackNumber: Int = 0,
    val duration: Double = 0.0,
    val format: String = "",
    val codec: String = "",
    val bitrate: Int = 0,
    val sampleRate: Int = 0,
    val bitDepth: Int = 0,
    val artworkId: String = "",
    val dominantColor: String = "#1DB954",
    val lyrics: String = "",
    val liked: Boolean = false
)

@Serializable
data class PlaylistDto(
    val id: String = "",
    val name: String = "",
    val description: String = "",
    val coverArtIds: List<String> = emptyList(),
    val trackCount: Int = 0,
    val totalDuration: Double = 0.0
)

@Serializable
data class LibraryStatsDto(
    val tracks: Int = 0,
    val albums: Int = 0,
    val artists: Int = 0,
    val playlists: Int = 0
)

@Serializable
data class HomeResponse(
    val recentlyPlayed: List<TrackDto> = emptyList(),
    val recentAlbums: List<AlbumDto> = emptyList(),
    val topTracks: List<TrackDto> = emptyList(),
    val artists: List<ArtistDto> = emptyList(),
    val playlists: List<PlaylistDto> = emptyList(),
    val stats: LibraryStatsDto = LibraryStatsDto()
)

@Serializable
data class SearchResponse(
    val tracks: List<TrackDto> = emptyList(),
    val albums: List<AlbumDto> = emptyList(),
    val artists: List<ArtistDto> = emptyList(),
    val playlists: List<PlaylistDto> = emptyList()
)

@Serializable
data class AlbumDetailResponse(
    val album: AlbumDto,
    val tracks: List<TrackDto> = emptyList()
)

@Serializable
data class ArtistDetailResponse(
    val artist: ArtistDto,
    val albums: List<AlbumDto> = emptyList(),
    val tracks: List<TrackDto> = emptyList()
)

@Serializable
data class PlaylistDetailResponse(
    val playlist: PlaylistDto,
    val tracks: List<TrackDto> = emptyList()
)

@Serializable
data class TracksResponse(val tracks: List<TrackDto> = emptyList())

@Serializable
data class AlbumsResponse(val albums: List<AlbumDto> = emptyList())

@Serializable
data class ArtistsResponse(val artists: List<ArtistDto> = emptyList())

@Serializable
data class PlaylistsResponse(val playlists: List<PlaylistDto> = emptyList())

@Serializable
data class LikeResponse(val liked: Boolean = false)
