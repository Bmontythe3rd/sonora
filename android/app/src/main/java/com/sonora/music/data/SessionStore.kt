package com.sonora.music.data

import android.content.Context
import android.content.SharedPreferences
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey

class SessionStore(context: Context) {
    private val prefs: SharedPreferences = createEncryptedPrefs(context)

    private fun createEncryptedPrefs(context: Context): SharedPreferences {
        return runCatching {
            val masterKey = MasterKey.Builder(context)
                .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
                .build()
            EncryptedSharedPreferences.create(
                context,
                "sonora_secure_session",
                masterKey,
                EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
                EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM
            )
        }.getOrElse {
            context.getSharedPreferences("sonora_session_fallback", Context.MODE_PRIVATE)
        }
    }

    var serverUrl: String
        get() = prefs.getString("server_url", "") ?: ""
        set(value) = prefs.edit().putString("server_url", value.trim().trimEnd('/')).apply()

    var token: String
        get() = prefs.getString("token", "") ?: ""
        set(value) = prefs.edit().putString("token", value).apply()

    var username: String
        get() = prefs.getString("username", "") ?: ""
        set(value) = prefs.edit().putString("username", value).apply()

    var isAdmin: Boolean
        get() = prefs.getBoolean("is_admin", false)
        set(value) = prefs.edit().putBoolean("is_admin", value).apply()

    var quality: String
        get() = prefs.getString("quality", "192") ?: "192"
        set(value) = prefs.edit().putString("quality", value).apply()

    var streamFormat: String
        get() = prefs.getString("stream_format", "mp3") ?: "mp3"
        set(value) = prefs.edit().putString("stream_format", value).apply()

    val isLoggedIn: Boolean
        get() = serverUrl.isNotBlank() && token.isNotBlank()

    fun clearAuth() {
        prefs.edit()
            .remove("token")
            .remove("is_admin")
            .apply()
    }
}
