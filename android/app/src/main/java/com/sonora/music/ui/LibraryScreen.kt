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

@Composable
fun LibraryScreen(
    api: SonoraApi,
    playlists: List<PlaylistDto>,
    likedCount: Int,
    isAdmin: Boolean,
    canManagePlaylists: Boolean,
    onCreatePlaylist: () -> Unit,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onOpenPlaylist: (String) -> Unit,
    onOpenLikes: () -> Unit,
    onOpenSettings: () -> Unit,
    onOpenAdmin: () -> Unit
) {
    var filter by remember { mutableStateOf("Playlists") }
    var searchFilter by remember { mutableStateOf("") }
    var showSearchBar by remember { mutableStateOf(false) }
    var albums by remember { mutableStateOf<List<AlbumDto>>(emptyList()) }
    var artists by remember { mutableStateOf<List<ArtistDto>>(emptyList()) }

    LaunchedEffect(Unit) {
        runCatching { albums = api.albums().albums }
        runCatching { artists = api.artists().artists }
    }

    val q = searchFilter.trim().lowercase()
    val filteredPlaylists = remember(playlists, q) {
        if (q.isEmpty()) playlists else playlists.filter { it.name.lowercase().contains(q) }
    }
    val filteredAlbums = remember(albums, q) {
        if (q.isEmpty()) albums else albums.filter {
            it.title.lowercase().contains(q) || it.artistName.lowercase().contains(q)
        }
    }
    val filteredArtists = remember(artists, q) {
        if (q.isEmpty()) artists else artists.filter { it.name.lowercase().contains(q) }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(14.dp))
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text("Your Library", fontSize = 25.sp, fontWeight = FontWeight.Black, color = Color.White)
            Row(verticalAlignment = Alignment.CenterVertically) {
                IconButton(onClick = {
                    showSearchBar = !showSearchBar
                    if (!showSearchBar) searchFilter = ""
                }) {
                    Icon(Icons.Rounded.Search, "Filter library", tint = if (showSearchBar) SpotifyGreen else Color.White)
                }
                if (canManagePlaylists) {
                    IconButton(onClick = onCreatePlaylist) {
                        Icon(Icons.Rounded.Add, "Create playlist", tint = Color.White, modifier = Modifier.size(26.dp))
                    }
                }
                if (isAdmin) {
                    IconButton(onClick = onOpenAdmin) {
                        Icon(Icons.Rounded.AdminPanelSettings, "Admin Console", tint = SpotifyGreen)
                    }
                }
                IconButton(onClick = onOpenSettings) {
                    Icon(Icons.Rounded.Settings, "Settings", tint = SpotifySubdued)
                }
            }
        }

        if (showSearchBar) {
            OutlinedTextField(
                value = searchFilter,
                onValueChange = { searchFilter = it },
                placeholder = { Text("Filter $filter...") },
                singleLine = true,
                trailingIcon = {
                    if (searchFilter.isNotEmpty()) {
                        IconButton(onClick = { searchFilter = "" }) {
                            Icon(Icons.Rounded.Close, "Clear")
                        }
                    }
                },
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(bottom = 8.dp)
            )
        }

        // Filter Chips
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(vertical = 8.dp)) {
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
                // Liked Songs pinned row
                if (q.isEmpty() || "liked songs".contains(q)) {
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
                                Text("Playlist • $likedCount songs", color = SpotifySubdued, fontSize = 12.sp)
                            }
                        }
                    }
                }

                // Inline "+ Create Playlist" tile
                if (canManagePlaylists && q.isEmpty()) {
                    item {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onCreatePlaylist() }
                                .padding(vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Box(
                                modifier = Modifier
                                    .size(56.dp)
                                    .clip(RoundedCornerShape(8.dp))
                                    .background(SpotifyElevated),
                                contentAlignment = Alignment.Center
                            ) {
                                Icon(Icons.Rounded.Add, null, tint = SpotifyGreen, modifier = Modifier.size(28.dp))
                            }
                            Spacer(Modifier.width(12.dp))
                            Column {
                                Text("Create Playlist", color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp)
                                Text("Start a new collection", color = SpotifySubdued, fontSize = 12.sp)
                            }
                        }
                    }
                }

                items(filteredPlaylists, key = { it.id }) { pl ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onOpenPlaylist(pl.id) }
                            .padding(vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        PlaylistMosaicArt(api, pl.coverArtIds, Modifier.size(56.dp))
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text(pl.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text("Playlist • ${pl.trackCount} songs", color = SpotifySubdued, fontSize = 12.sp)
                        }
                    }
                }
            } else if (filter == "Albums") {
                items(filteredAlbums, key = { it.id }) { al ->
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
                items(filteredArtists, key = { it.id }) { ar ->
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
}
