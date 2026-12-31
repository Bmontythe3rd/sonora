package com.sonora.music.ui

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

val SpotifyGreen = Color(0xFF1DB954)
val SpotifyBlack = Color(0xFF000000)
val SpotifySurface = Color(0xFF121212)
val SpotifyCard = Color(0xFF181818)
val SpotifyElevated = Color(0xFF282828)
val SpotifySubdued = Color(0xFFB3B3B3)
val SpotifyDanger = Color(0xFFE53935)
val SpotifyWarning = Color(0xFFFFB300)

private val SonoraColorScheme = darkColorScheme(
    primary = SpotifyGreen,
    onPrimary = Color.Black,
    background = SpotifySurface,
    onBackground = Color.White,
    surface = SpotifySurface,
    onSurface = Color.White,
    surfaceVariant = SpotifyCard,
    onSurfaceVariant = SpotifySubdued
)

@Composable
fun SonoraTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = SonoraColorScheme,
        content = content
    )
}

fun parseHexColor(hex: String?, fallback: Color = SpotifyGreen): Color {
    if (hex.isNullOrBlank()) return fallback
    return runCatching {
        val clean = hex.removePrefix("#")
        Color(("FF$clean").toLong(16))
    }.getOrDefault(fallback)
}

fun formatTimeMs(ms: Long): String {
    val totalSec = (ms / 1000L).coerceAtLeast(0L)
    val mins = totalSec / 60
    val secs = totalSec % 60
    return "%d:%02d".format(mins, secs)
}

fun formatDurationSec(sec: Double): String {
    val total = sec.toLong().coerceAtLeast(0L)
    val h = total / 3600
    val m = (total % 3600) / 60
    val s = total % 60
    return if (h > 0) "%d:%02d:%02d".format(h, m, s) else "%d:%02d".format(m, s)
}

fun formatTotalTime(sec: Double): String {
    val mins = (sec / 60.0).toLong().coerceAtLeast(0L)
    if (mins < 1) return "< 1 min"
    val h = mins / 60
    val m = mins % 60
    return if (h > 0) "${h}h ${m}m" else "${m} min"
}

fun formatBytes(bytes: Long): String {
    if (bytes <= 0L) return "0 B"
    val units = arrayOf("B", "KB", "MB", "GB", "TB")
    var v = bytes.toDouble()
    var i = 0
    while (v >= 1024.0 && i < units.lastIndex) {
        v /= 1024.0
        i++
    }
    return if (i >= 2) "%.1f %s".format(v, units[i]) else "%.0f %s".format(v, units[i])
}
