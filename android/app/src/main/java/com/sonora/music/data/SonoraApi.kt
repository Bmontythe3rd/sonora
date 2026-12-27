package com.sonora.music.data

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.IOException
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

    fun artworkUrl(artworkId: String): String? {
        if (artworkId.isBlank() || session.serverUrl.isBlank()) return null
        return "${session.serverUrl}/api/art/${URLEncoder.encode(artworkId, "UTF-8")}"
    }

    fun streamUrl(trackId: String): String {
        val q = session.quality
        val formatParam = if (q == "original") "" else "&format=mp3"
        return "${session.serverUrl}/api/stream/${URLEncoder.encode(trackId, "UTF-8")}" +
            "?token=${URLEncoder.encode(session.token, "UTF-8")}&quality=$q$formatParam"
    }

    suspend fun login(baseUrl: String, username: String, password: String): AuthResponse =
        withContext(Dispatchers.IO) {
            val cleanBase = baseUrl.trim().trimEnd('/')
            val payload = """{"username":${jsonString(username)},"password":${jsonString(password)}}"""
            val req = Request.Builder()
                .url("$cleanBase/api/auth/login")
                .post(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) {
                    throw IOException("Login failed (${resp.code}): $body")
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
            val cleanBase = baseUrl.trim().trimEnd('/')
            val payload = """{"challengeToken":${jsonString(challengeToken)},"code":${jsonString(code)}}"""
            val req = Request.Builder()
                .url("$cleanBase/api/auth/login/2fa")
                .post(payload.toRequestBody(jsonMedia))
                .build()
            client.newCall(req).execute().use { resp ->
                val body = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) {
                    throw IOException("2FA verification failed (${resp.code}): $body")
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
            if (!resp.isSuccessful) throw IOException("HTTP ${resp.code}: $body")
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
                if (!resp.isSuccessful) throw IOException("HTTP ${resp.code}: $body")
                body
            }
        }

    private fun jsonString(s: String): String =
        "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"") + "\""
}
