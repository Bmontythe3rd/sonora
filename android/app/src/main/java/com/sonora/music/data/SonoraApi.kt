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
        .readTimeout(20, TimeUnit.SECONDS)
        .build()

    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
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

    fun artworkUrl(artworkId: String): String? {
        if (artworkId.isBlank() || session.serverUrl.isBlank()) return null
        return "${session.serverUrl}/api/art/${URLEncoder.encode(artworkId, "UTF-8")}"
    }

    /**
     * Returns the stream endpoint URL without embedding auth tokens in the query string;
     * PlaybackService attaches the Authorization: Bearer header directly on ExoPlayer requests.
     */
    fun streamUrl(trackId: String): String {
        val q = session.quality
        val formatParam = if (q == "original") "" else "&format=mp3"
        return "${session.serverUrl}/api/stream/${URLEncoder.encode(trackId, "UTF-8")}?quality=$q$formatParam"
    }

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
                    throw IOException("Login failed (${resp.code})")
                }
                val parsed = json.decodeFromString<AuthResponse>(body)
                session.serverUrl = cleanBase
                if (!parsed.requires2FA && parsed.token.isNotBlank()) {
                    session.token = parsed.token
                    session.username = parsed.user.displayName.ifBlank { parsed.user.username }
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
                    throw IOException("2FA verification failed (${resp.code})")
                }
                val parsed = json.decodeFromString<AuthResponse>(body)
                session.serverUrl = cleanBase
                session.token = parsed.token
                session.username = parsed.user.displayName.ifBlank { parsed.user.username }
                parsed
            }
        }

    suspend fun home(): HomeResponse = get("/api/home")
    suspend fun search(query: String): SearchResponse =
        get("/api/search?q=${URLEncoder.encode(query, "UTF-8")}")
    suspend fun album(id: String): AlbumDetailResponse = get("/api/albums/$id")
    suspend fun artist(id: String): ArtistDetailResponse = get("/api/artists/$id")
    suspend fun playlist(id: String): PlaylistDetailResponse = get("/api/playlists/$id")
    suspend fun likes(): TracksResponse = get("/api/likes")
    suspend fun albums(): AlbumsResponse = get("/api/albums?limit=200&sort=recent")
    suspend fun artists(): ArtistsResponse = get("/api/artists?limit=200&sort=name")
    suspend fun playlists(): PlaylistsResponse = get("/api/playlists")

    suspend fun toggleLike(trackId: String): Boolean =
        post<LikeResponse>("/api/tracks/$trackId/like", "{}").liked

    suspend fun recordPlay(trackId: String) {
        runCatching { postRaw("/api/tracks/$trackId/play", "{}") }
    }

    suspend fun triggerScan() {
        runCatching { postRaw("/api/admin/scan", "{}") }
    }

    private suspend inline fun <reified T> get(path: String): T = withContext(Dispatchers.IO) {
        val req = Request.Builder()
            .url("${session.serverUrl}$path")
            .header("Authorization", "Bearer ${session.token}")
            .get()
            .build()
        client.newCall(req).execute().use { resp ->
            val body = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) throw IOException("HTTP ${resp.code}")
            json.decodeFromString<T>(body)
        }
    }

    private suspend inline fun <reified T> post(path: String, payload: String): T =
        withContext(Dispatchers.IO) {
            val body = postRaw(path, payload)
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
                if (!resp.isSuccessful) throw IOException("HTTP ${resp.code}")
                body
            }
        }
}
