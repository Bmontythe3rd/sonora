package com.sonora.music.data

import android.content.Context
import android.content.SharedPreferences

class SessionStore(context: Context) {
    private val prefs: SharedPreferences =
        context.getSharedPreferences("sonora_session", Context.MODE_PRIVATE)

    var serverUrl: String
        get() = prefs.getString("server_url", "") ?: ""
        set(value) = prefs.edit().putString("server_url", value.trim().trimEnd('/')).apply()

    var token: String
        get() = prefs.getString("token", "") ?: ""
        set(value) = prefs.edit().putString("token", value).apply()

    var username: String
        get() = prefs.getString("username", "") ?: ""
        set(value) = prefs.edit().putString("username", value).apply()

    var quality: String
        get() = prefs.getString("quality", "192") ?: "192"
        set(value) = prefs.edit().putString("quality", value).apply()

    val isLoggedIn: Boolean
        get() = serverUrl.isNotBlank() && token.isNotBlank()

    fun clearAuth() {
        prefs.edit().remove("token").apply()
    }
}
