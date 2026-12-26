package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.sonora.music.data.*
import kotlinx.coroutines.launch

@Composable
fun LibraryScreen(
    session: SessionStore,
    api: SonoraApi,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onOpenPlaylist: (String) -> Unit,
    onOpenLikes: () -> Unit,
    onLogout: () -> Unit
) {
    var filter by remember { mutableStateOf("Playlists") }
    var playlists by remember { mutableStateOf<List<PlaylistDto>>(emptyList()) }
    var albums by remember { mutableStateOf<List<AlbumDto>>(emptyList()) }
    var artists by remember { mutableStateOf<List<ArtistDto>>(emptyList()) }
    var quality by remember { mutableStateOf(session.quality) }
    var showQualityDialog by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    LaunchedEffect(Unit) {
        runCatching { playlists = api.playlists().playlists }
        runCatching { albums = api.albums().albums }
        runCatching { artists = api.artists().artists }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(16.dp))
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text("Your Library", fontSize = 26.sp, fontWeight = FontWeight.Black, color = Color.White)
            Row {
                IconButton(onClick = { showQualityDialog = true }) {
                    Icon(Icons.Rounded.Tune, "Audio Quality", tint = SpotifySubdued)
                }
                IconButton(onClick = { scope.launch { api.triggerScan() } }) {
                    Icon(Icons.Rounded.Refresh, "Rescan Server", tint = SpotifySubdued)
                }
                IconButton(onClick = onLogout) {
                    Icon(Icons.Rounded.Logout, "Log Out", tint = SpotifySubdued)
                }
            }
        }

        // Filter Chips
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(vertical = 10.dp)) {
            listOf("Playlists", "Albums", "Artists").forEach { tab ->
                val selected = filter == tab
                Box(
                    modifier = Modifier
                        .clip(CircleShape)
                        .background(if (selected) SpotifyGreen else SpotifyElevated)
                        .clickable { filter = tab }
                        .padding(horizontal = 16.dp, vertical = 7.dp)
                ) {
                    Text(
                        tab,
                        color = if (selected) Color.Black else Color.White,
                        fontWeight = FontWeight.SemiBold,
                        fontSize = 13.sp
                    )
                }
            }
        }

        LazyColumn(contentPadding = PaddingValues(bottom = 140.dp)) {
            if (filter == "Playlists") {
                item {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onOpenLikes() }
                            .padding(vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(
                            modifier = Modifier
                                .size(56.dp)
                                .clip(RoundedCornerShape(8.dp))
                                .background(Brush.linearGradient(listOf(Color(0xFF450AF5), Color(0xFFC4EFD9)))),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.Favorite, null, tint = Color.White)
                        }
                        Spacer(Modifier.width(12.dp))
                        Column {
                            Text("Liked Songs", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 15.sp)
                            Text("Pinned playlist", color = SpotifySubdued, fontSize = 12.sp)
                        }
                    }
                }
                items(playlists) { pl ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onOpenPlaylist(pl.id) }
                            .padding(vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CoverArt(api.artworkUrl(pl.coverArtIds.firstOrNull().orEmpty()), pl.name, Modifier.size(56.dp))
                        Spacer(Modifier.width(12.dp))
                        Column {
                            Text(pl.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp)
                            Text("Playlist • ${pl.trackCount} songs", color = SpotifySubdued, fontSize = 12.sp)
                        }
                    }
                }
            } else if (filter == "Albums") {
                items(albums) { al ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onOpenAlbum(al.id) }
                            .padding(vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CoverArt(api.artworkUrl(al.artworkId), al.title, Modifier.size(56.dp))
                        Spacer(Modifier.width(12.dp))
                        Column {
                            Text(al.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text(al.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                    }
                }
            } else {
                items(artists) { ar ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onOpenArtist(ar.id) }
                            .padding(vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CoverArt(api.artworkUrl(ar.artworkId), ar.name, Modifier.size(56.dp), isArtist = true)
                        Spacer(Modifier.width(12.dp))
                        Column {
                            Text(ar.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp)
                            Text("${ar.albumCount} albums • ${ar.trackCount} songs", color = SpotifySubdued, fontSize = 12.sp)
                        }
                    }
                }
            }
        }
    }

    if (showQualityDialog) {
        AlertDialog(
            onDismissRequest = { showQualityDialog = false },
            containerColor = SpotifyElevated,
            title = { Text("Streaming Quality", color = Color.White, fontWeight = FontWeight.Bold) },
            text = {
                Column {
                    listOf(
                        "original" to "Original (Lossless / Direct)",
                        "320" to "Very High (320 kbps MP3)",
                        "192" to "Normal (192 kbps MP3)",
                        "128" to "Data Saver (128 kbps MP3)"
                    ).forEach { (value, label) ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable {
                                    quality = value
                                    session.quality = value
                                    showQualityDialog = false
                                }
                                .padding(vertical = 10.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            RadioButton(selected = quality == value, onClick = {
                                quality = value
                                session.quality = value
                                showQualityDialog = false
                            })
                            Spacer(Modifier.width(8.dp))
                            Text(label, color = Color.White, fontSize = 14.sp)
                        }
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { showQualityDialog = false }) { Text("Close", color = SpotifyGreen) }
            }
        )
    }
}
