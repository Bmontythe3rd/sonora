package com.sonora.music.data

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.IOException
import java.net.URI
import java.net.URLEncoder
import java.util.concurrent.TimeUnit

class SonoraApi(private val session: SessionStore) {
    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(25, TimeUnit.SECONDS)
        .build()

    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        encodeDefaults = true
    }

    private val jsonMedia = "application/json; charset=utf-8".toMediaType()

    /**
     * Enforces HTTPS for all public internet hosts while permitting HTTP only on
     * private RFC 1918 LAN IPs, Tailscale (100.64.0.0/10), loopback, and .local/.lan hosts.
     */
    private fun validateServerUrl(rawUrl: String): String {
        val clean = rawUrl.trim().trimEnd('/')
        val uri = runCatching { URI(clean) }.getOrNull()
            ?: throw IOException("Invalid server URL")
        val scheme = uri.scheme?.lowercase().orEmpty()
        val host = uri.host?.lowercase().orEmpty()
        if (scheme != "https" && scheme != "http") {
            throw IOException("Server URL must start with https:// or http://")
        }
        if (host.isBlank()) {
            throw IOException("Server URL must include a hostname or IP address")
        }
        if (scheme == "http" && !isPrivateLanHost(host)) {
            throw IOException("HTTPS is required for public servers. Use http:// only on your local LAN or VPN.")
        }
        return clean
    }

    private fun isPrivateLanHost(host: String): Boolean {
        if (host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "10.0.2.2") return true
        if (host.endsWith(".local") || host.endsWith(".lan") || host.endsWith(".home") || host.endsWith(".internal")) return true
        if (host.startsWith("192.168.") || host.startsWith("10.")) return true
        val parts = host.split(".")
        if (parts.size == 4) {
            val a = parts[0].toIntOrNull()
            val b = parts[1].toIntOrNull()
            if (a == 172 && b != null && b in 16..31) return true
            if (a == 100 && b != null && b in 64..127) return true // Tailscale / CGNAT
        }
        return false
    }

    private fun encodeSegment(v: String): String = URLEncoder.encode(v, "UTF-8").replace("+", "%20")

    private fun extractError(code: Int, body: String): String {
        val parsed = runCatching { json.decodeFromString<ApiErrorResponse>(body) }.getOrNull()
        return parsed?.error?.takeIf { it.isNotBlank() } ?: "HTTP $code"
    }

    fun artworkUrl(artworkId: String): String? {
        if (artworkId.isBlank() || session.serverUrl.isBlank()) return null
        return "${session.serverUrl}/api/art/${encodeSegment(artworkId)}"
    }

    /**
     * Returns the stream endpoint URL without embedding auth tokens in the query string;
     * PlaybackService attaches the Authorization: Bearer header directly on ExoPlayer requests.
     */
    fun streamUrl(trackId: String): String {
        val q = session.quality
        val fmt = session.streamFormat.ifBlank { "mp3" }
        val formatParam = if (q == "original") "" else "&format=${encodeSegment(fmt)}"
        return "${session.serverUrl}/api/stream/${encodeSegment(trackId)}?quality=${encodeSegment(q)}$formatParam"
    }

    // --- Authentication & Account ---

    suspend fun login(baseUrl: String, username: String, password: String): AuthResponse =
        withContext(Dispatchers.IO) {
            val cleanBase = validateServerUrl(baseUrl)
            val payload = json.encodeToString(LoginRequest(username = username, password = password))
            val req = Request.Builder()
                .url("$cleanBase/api/auth/login")
                .post(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) {
                    throw IOException(extractError(resp.code, body))
                }
                val parsed = json.decodeFromString<AuthResponse>(body)
                session.serverUrl = cleanBase
                if (!parsed.requires2FA && parsed.token.isNotBlank()) {
                    session.token = parsed.token
                    session.username = parsed.user.displayName.ifBlank { parsed.user.username }
                    session.isAdmin = parsed.user.isAdmin
                }
                parsed
            }
        }

    suspend fun verify2FA(baseUrl: String, challengeToken: String, code: String): AuthResponse =
        withContext(Dispatchers.IO) {
            val cleanBase = validateServerUrl(baseUrl)
            val payload = json.encodeToString(Verify2FARequest(challengeToken = challengeToken, code = code))
            val req = Request.Builder()
                .url("$cleanBase/api/auth/login/2fa")
                .post(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) {
                    throw IOException(extractError(resp.code, body))
                }
                val parsed = json.decodeFromString<AuthResponse>(body)
                session.serverUrl = cleanBase
                session.token = parsed.token
                session.username = parsed.user.displayName.ifBlank { parsed.user.username }
                session.isAdmin = parsed.user.isAdmin
                parsed
            }
        }

    suspend fun me(): UserDto {
        val user = get<UserDto>("/api/auth/me")
        session.username = user.displayName.ifBlank { user.username }
        session.isAdmin = user.isAdmin
        return user
    }

    suspend fun changePassword(currentPassword: String, newPassword: String): ChangePasswordResponse {
        val payload = json.encodeToString(ChangePasswordRequest(currentPassword, newPassword))
        val res = post<ChangePasswordResponse>("/api/auth/password", payload)
        if (res.token.isNotBlank()) {
            session.token = res.token
        }
        return res
    }

    // --- Library & Discovery ---

    suspend fun home(): HomeResponse = get("/api/home")
    suspend fun search(query: String): SearchResponse =
        get("/api/search?q=${URLEncoder.encode(query, "UTF-8")}")
    suspend fun album(id: String): AlbumDetailResponse = get("/api/albums/${encodeSegment(id)}")
    suspend fun artist(id: String): ArtistDetailResponse = get("/api/artists/${encodeSegment(id)}")
    suspend fun playlist(id: String): PlaylistDetailResponse = get("/api/playlists/${encodeSegment(id)}")
    suspend fun likes(): TracksResponse = get("/api/likes")
    suspend fun albums(sort: String = "recent", genre: String = ""): AlbumsResponse {
        val genreParam = if (genre.isNotBlank()) "&genre=${URLEncoder.encode(genre, "UTF-8")}" else ""
        return get("/api/albums?limit=200&sort=${encodeSegment(sort)}$genreParam")
    }
    suspend fun artists(): ArtistsResponse = get("/api/artists?limit=200&sort=name")
    suspend fun genres(): GenresResponse = get("/api/genres")
    suspend fun playlists(): PlaylistsResponse = get("/api/playlists")

    suspend fun toggleLike(trackId: String): Boolean =
        post<LikeResponse>("/api/tracks/${encodeSegment(trackId)}/like", "{}").liked

    suspend fun recordPlay(trackId: String) {
        runCatching { postRaw("/api/tracks/${encodeSegment(trackId)}/play", "{}") }
    }

    // --- Playlist Management ---

    suspend fun createPlaylist(name: String, description: String = ""): PlaylistDto {
        val payload = json.encodeToString(CreatePlaylistRequest(name.trim(), description.trim()))
        return post("/api/playlists", payload)
    }

    suspend fun updatePlaylist(id: String, name: String, description: String = "") {
        val payload = json.encodeToString(CreatePlaylistRequest(name.trim(), description.trim()))
        putRaw("/api/playlists/${encodeSegment(id)}", payload)
    }

    suspend fun deletePlaylist(id: String) {
        deleteRaw("/api/playlists/${encodeSegment(id)}")
    }

    suspend fun addTrackToPlaylist(playlistId: String, trackId: String) {
        val payload = json.encodeToString(AddPlaylistTrackRequest(trackId))
        postRaw("/api/playlists/${encodeSegment(playlistId)}/tracks", payload)
    }

    suspend fun removeTrackFromPlaylist(playlistId: String, trackId: String) {
        deleteRaw("/api/playlists/${encodeSegment(playlistId)}/tracks/${encodeSegment(trackId)}")
    }

    // --- Admin: Library, Scanner & Enrichment ---

    suspend fun stats(): StatsResponse = get("/api/admin/stats")
    suspend fun scanStatus(): ScanStatusDto = get("/api/admin/scan")

    suspend fun triggerScan(full: Boolean = false): ScanTriggerResponse =
        post("/api/admin/scan?full=$full", "{}")

    suspend fun triggerEnrich() {
        postRaw("/api/admin/enrich", "{}")
    }

    // --- Admin: Users & Access Control ---

    suspend fun adminUsers(): AdminUsersResponse = get("/api/admin/users")

    suspend fun adminCreateUser(req: AdminCreateUserRequest): UserDto =
        post<AdminUserResponse>("/api/admin/users", json.encodeToString(req)).user

    suspend fun adminUpdateUser(id: String, req: AdminUpdateUserRequest): UserDto =
        put<AdminUserResponse>("/api/admin/users/${encodeSegment(id)}", json.encodeToString(req)).user

    suspend fun adminDeleteUser(id: String) {
        deleteRaw("/api/admin/users/${encodeSegment(id)}")
    }

    suspend fun adminResetUser2FA(id: String): UserDto =
        post<AdminUserResponse>("/api/admin/users/${encodeSegment(id)}/reset-2fa", "{}").user

    suspend fun adminRevokeUserSessions(id: String) {
        postRaw("/api/admin/users/${encodeSegment(id)}/revoke-sessions", "{}")
    }

    // --- Admin: Music Sources (NAS & Local/NFS) ---

    suspend fun adminSources(): AdminSourcesResponse = get("/api/admin/sources")

    suspend fun adminTestSource(payload: AdminSourcePayload): AdminSourceTestResponse =
        post("/api/admin/sources/test", json.encodeToString(payload))

    suspend fun adminCreateSource(payload: AdminSourcePayload): MusicSourceDto =
        post<AdminSourceResponse>("/api/admin/sources", json.encodeToString(payload)).source

    suspend fun adminUpdateSource(id: String, payload: AdminSourcePayload): MusicSourceDto =
        put<AdminSourceResponse>("/api/admin/sources/${encodeSegment(id)}", json.encodeToString(payload)).source

    suspend fun adminScanSource(id: String, full: Boolean = false): ScanTriggerResponse =
        post("/api/admin/sources/${encodeSegment(id)}/scan?full=$full", "{}")

    suspend fun adminDeleteSource(id: String) {
        deleteRaw("/api/admin/sources/${encodeSegment(id)}")
    }

    // --- HTTP Helpers ---

    private suspend inline fun <reified T> get(path: String): T = withContext(Dispatchers.IO) {
        val req = Request.Builder()
            .url("${session.serverUrl}$path")
            .header("Authorization", "Bearer ${session.token}")
            .get()
            .build()
        client.newCall(req).execute().use { resp ->
            val body = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) throw IOException(extractError(resp.code, body))
            json.decodeFromString<T>(body)
        }
    }

    private suspend inline fun <reified T> post(path: String, payload: String): T =
        withContext(Dispatchers.IO) {
            val body = postRaw(path, payload)
            json.decodeFromString<T>(body)
        }

    private suspend inline fun <reified T> put(path: String, payload: String): T =
        withContext(Dispatchers.IO) {
            val body = putRaw(path, payload)
            json.decodeFromString<T>(body)
        }

    private suspend fun postRaw(path: String, payload: String): String =
        withContext(Dispatchers.IO) {
            val req = Request.Builder()
                .url("${session.serverUrl}$path")
                .header("Authorization", "Bearer ${session.token}")
                .post(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) throw IOException(extractError(resp.code, body))
                body
            }
        }

    private suspend fun putRaw(path: String, payload: String): String =
        withContext(Dispatchers.IO) {
            val req = Request.Builder()
                .url("${session.serverUrl}$path")
                .header("Authorization", "Bearer ${session.token}")
                .put(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) throw IOException(extractError(resp.code, body))
                body
            }
        }

    private suspend fun deleteRaw(path: String): String =
        withContext(Dispatchers.IO) {
            val req = Request.Builder()
                .url("${session.serverUrl}$path")
                .header("Authorization", "Bearer ${session.token}")
                .delete()
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) throw IOException(extractError(resp.code, body))
                body
            }
        }
}
