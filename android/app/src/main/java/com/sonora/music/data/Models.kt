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
data class ChangePasswordRequest(
    val currentPassword: String,
    val newPassword: String
)

@Serializable
data class ChangePasswordResponse(
    val ok: Boolean = false,
    val token: String = ""
)

@Serializable
data class ApiErrorResponse(
    val error: String = ""
)

@Serializable
data class UserDto(
    val id: String = "",
    val username: String = "",
    val displayName: String = "",
    val isAdmin: Boolean = false,
    val role: String = "listener",
    val isActive: Boolean = true,
    val canStream: Boolean = true,
    val canManagePlaylists: Boolean = true,
    val canDownload: Boolean = true,
    val totpEnabled: Boolean = false,
    val lastLoginAt: Long = 0L,
    val createdAt: Long = 0L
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
    val albumArtist: String = "",
    val title: String = "",
    val trackNumber: Int = 0,
    val discNumber: Int = 1,
    val duration: Double = 0.0,
    val year: Int = 0,
    val genre: String = "",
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
    val userId: String = "",
    val name: String = "",
    val description: String = "",
    val artworkId: String = "",
    val coverArtIds: List<String> = emptyList(),
    val trackCount: Int = 0,
    val totalDuration: Double = 0.0
)

@Serializable
data class CreatePlaylistRequest(
    val name: String,
    val description: String = ""
)

@Serializable
data class AddPlaylistTrackRequest(
    val trackId: String
)

@Serializable
data class GenreSummaryDto(
    val name: String = "",
    val trackCount: Int = 0,
    val albumCount: Int = 0,
    val artworkId: String = ""
)

@Serializable
data class GenresResponse(
    val genres: List<GenreSummaryDto> = emptyList()
)

@Serializable
data class LibraryStatsDto(
    val tracks: Int = 0,
    val albums: Int = 0,
    val artists: Int = 0,
    val playlists: Int = 0,
    val totalDuration: Double = 0.0,
    val totalBytes: Long = 0L,
    val genres: Int = 0
)

@Serializable
data class ScanStatusDto(
    val scanning: Boolean = false,
    val scannedFiles: Int = 0,
    val addedOrUpdated: Int = 0,
    val removedFiles: Int = 0,
    val errorCount: Int = 0,
    val lastScanAt: Long = 0L,
    val lastDurationMs: Long = 0L,
    val currentFile: String = ""
)

@Serializable
data class StatsResponse(
    val stats: LibraryStatsDto = LibraryStatsDto(),
    val scanStatus: ScanStatusDto = ScanStatusDto(),
    val musicDir: String = "",
    val enableEnrichment: Boolean = true
)

@Serializable
data class ScanTriggerResponse(
    val started: Boolean = false,
    val status: ScanStatusDto = ScanStatusDto()
)

@Serializable
data class HomeResponse(
    val recentlyPlayed: List<TrackDto> = emptyList(),
    val recentAlbums: List<AlbumDto> = emptyList(),
    val topTracks: List<TrackDto> = emptyList(),
    val artists: List<ArtistDto> = emptyList(),
    val playlists: List<PlaylistDto> = emptyList(),
    val stats: LibraryStatsDto = LibraryStatsDto(),
    val scanStatus: ScanStatusDto = ScanStatusDto()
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

// --- Admin User Management DTOs ---

@Serializable
data class AdminUsersResponse(
    val users: List<UserDto> = emptyList()
)

@Serializable
data class AdminUserResponse(
    val user: UserDto = UserDto()
)

@Serializable
data class AdminCreateUserRequest(
    val username: String,
    val displayName: String,
    val password: String,
    val role: String,
    val isActive: Boolean,
    val canStream: Boolean,
    val canManagePlaylists: Boolean,
    val canDownload: Boolean
)

@Serializable
data class AdminUpdateUserRequest(
    val displayName: String,
    val role: String,
    val isActive: Boolean,
    val canStream: Boolean,
    val canManagePlaylists: Boolean,
    val canDownload: Boolean,
    val newPassword: String? = null
)

// --- Admin Music Sources (NAS & Local/NFS) DTOs ---

@Serializable
data class MusicSourceDto(
    val id: String = "",
    val name: String = "",
    val type: String = "smb",
    val syncMode: String = "stream",
    val localPath: String = "",
    val host: String = "",
    val port: Int = 445,
    val share: String = "",
    val subpath: String = "",
    val username: String = "",
    val hasPassword: Boolean = false,
    val domain: String = "",
    val enabled: Boolean = true,
    val lastSyncAt: Long = 0L,
    val lastError: String = "",
    val trackCount: Int = 0,
    val createdAt: Long = 0L
)

@Serializable
data class AdminSourcesResponse(
    val sources: List<MusicSourceDto> = emptyList(),
    val defaultDir: String = ""
)

@Serializable
data class AdminSourceResponse(
    val source: MusicSourceDto = MusicSourceDto()
)

@Serializable
data class AdminSourceTestResponse(
    val ok: Boolean = false,
    val message: String = ""
)

@Serializable
data class AdminSourcePayload(
    val name: String = "",
    val type: String = "smb",
    val syncMode: String = "stream",
    val localPath: String = "",
    val host: String = "",
    val port: Int = 445,
    val share: String = "",
    val subpath: String = "",
    val username: String = "",
    val password: String = "",
    val domain: String = "",
    val enabled: Boolean = true,
    val scanNow: Boolean = true
)
