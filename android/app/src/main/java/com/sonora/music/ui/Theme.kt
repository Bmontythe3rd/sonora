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
