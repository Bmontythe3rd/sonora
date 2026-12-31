package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Search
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
import com.sonora.music.data.GenreSummaryDto
import com.sonora.music.data.SearchResponse
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.TrackDto
import kotlinx.coroutines.delay

private val genreCardPalette = listOf(
    Color(0xFFDC148C),
    Color(0xFF006450),
    Color(0xFF8400E7),
    Color(0xFF1E3264),
    Color(0xFFE8115B),
    Color(0xFF148A08),
    Color(0xFFBC5900),
    Color(0xFF503750),
    Color(0xFF0D73EC),
    Color(0xFFB02897)
)

@Composable
fun SearchScreen(
    api: SonoraApi,
    currentTrackId: String?,
    likedTrackIds: Set<String>,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onOpenPlaylist: (String) -> Unit,
    onOpenGenre: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int, Boolean) -> Unit,
    onToggleLike: (TrackDto) -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit
) {
    var query by remember { mutableStateOf("") }
    var results by remember { mutableStateOf<SearchResponse?>(null) }
    var genres by remember { mutableStateOf<List<GenreSummaryDto>>(emptyList()) }

    LaunchedEffect(Unit) {
        runCatching { genres = api.genres().genres }
    }

    LaunchedEffect(query) {
        val q = query.trim()
        if (q.isEmpty()) {
            results = null
            return@LaunchedEffect
        }
        delay(220)
        runCatching { api.search(q) }.onSuccess { results = it }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(16.dp))
        Text("Search", fontSize = 26.sp, fontWeight = FontWeight.Black, color = Color.White)
        Spacer(Modifier.height(12.dp))

        TextField(
            value = query,
            onValueChange = { query = it },
            placeholder = { Text("Songs, artists, albums, or playlists", color = Color(0xFF555555)) },
            leadingIcon = { Icon(Icons.Rounded.Search, null, tint = Color.Black) },
            trailingIcon = {
                if (query.isNotEmpty()) {
                    IconButton(onClick = { query = "" }) {
                        Icon(Icons.Rounded.Close, null, tint = Color.Black)
                    }
                }
            },
            singleLine = true,
            shape = RoundedCornerShape(10.dp),
            colors = TextFieldDefaults.colors(
                focusedContainerColor = Color.White,
                unfocusedContainerColor = Color.White,
                focusedTextColor = Color.Black,
                unfocusedTextColor = Color.Black,
                focusedIndicatorColor = Color.Transparent,
                unfocusedIndicatorColor = Color.Transparent
            ),
            modifier = Modifier.fillMaxWidth()
        )

        Spacer(Modifier.height(14.dp))

        val res = results
        if (res == null) {
            // Spotify-style Browse All Genres Grid
            LazyColumn(contentPadding = PaddingValues(bottom = 140.dp)) {
                item {
                    Text(
                        "Browse genres",
                        fontWeight = FontWeight.Bold,
                        fontSize = 17.sp,
                        color = Color.White,
                        modifier = Modifier.padding(bottom = 12.dp)
                    )
                }
                if (genres.isEmpty()) {
                    item {
                        Box(
                            Modifier
                                .fillMaxWidth()
                                .padding(vertical = 48.dp),
                            contentAlignment = Alignment.Center
                        ) {
                            Text("Search your entire personal library", color = SpotifySubdued, fontSize = 14.sp)
                        }
                    }
                } else {
                    items(genres.chunked(2)) { pair ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(bottom = 10.dp),
                            horizontalArrangement = Arrangement.spacedBy(10.dp)
                        ) {
                            pair.forEach { g ->
                                val cardColor = genreCardPalette[kotlin.math.abs(g.name.hashCode()) % genreCardPalette.size]
                                Box(
                                    modifier = Modifier
                                        .weight(1f)
                                        .height(92.dp)
                                        .clip(RoundedCornerShape(10.dp))
                                        .background(
                                            Brush.linearGradient(
                                                listOf(cardColor, cardColor.copy(alpha = 0.72f))
                                            )
                                        )
                                        .clickable { onOpenGenre(g.name) }
                                        .padding(12.dp)
                                ) {
                                    Column(Modifier.align(Alignment.TopStart)) {
                                        Text(
                                            g.name,
                                            color = Color.White,
                                            fontWeight = FontWeight.Black,
                                            fontSize = 16.sp,
                                            maxLines = 2,
                                            overflow = TextOverflow.Ellipsis
                                        )
                                        Text(
                                            "${g.albumCount} albums",
                                            color = Color.White.copy(alpha = 0.8f),
                                            fontSize = 11.sp
                                        )
                                    }
                                }
                            }
                            if (pair.size == 1) Spacer(Modifier.weight(1f))
                        }
                    }
                }
            }
        } else {
            LazyColumn(contentPadding = PaddingValues(bottom = 140.dp)) {
                if (res.artists.isNotEmpty()) {
                    item {
                        Text("Artists", fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Color.White, modifier = Modifier.padding(vertical = 8.dp))
                    }
                    items(res.artists.take(5)) { ar ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onOpenArtist(ar.id) }
                                .padding(vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            CoverArt(api.artworkUrl(ar.artworkId), ar.name, Modifier.size(48.dp), isArtist = true)
                            Spacer(Modifier.width(12.dp))
                            Column {
                                Text(ar.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp)
                                Text("Artist", color = SpotifySubdued, fontSize = 12.sp)
                            }
                        }
                    }
                }

                if (res.albums.isNotEmpty()) {
                    item {
                        Text("Albums", fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Color.White, modifier = Modifier.padding(vertical = 8.dp))
                    }
                    items(res.albums.take(6)) { al ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onOpenAlbum(al.id) }
                                .padding(vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            CoverArt(api.artworkUrl(al.artworkId), al.title, Modifier.size(48.dp))
                            Spacer(Modifier.width(12.dp))
                            Column {
                                Text(al.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(al.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                        }
                    }
                }

                if (res.playlists.isNotEmpty()) {
                    item {
                        Text("Playlists", fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Color.White, modifier = Modifier.padding(vertical = 8.dp))
                    }
                    items(res.playlists.take(5)) { pl ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onOpenPlaylist(pl.id) }
                                .padding(vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            PlaylistMosaicArt(api, pl.coverArtIds, Modifier.size(48.dp))
                            Spacer(Modifier.width(12.dp))
                            Column {
                                Text(pl.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text("Playlist • ${pl.trackCount} songs", color = SpotifySubdued, fontSize = 12.sp)
                            }
                        }
                    }
                }

                if (res.tracks.isNotEmpty()) {
                    item {
                        Text("Songs", fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Color.White, modifier = Modifier.padding(vertical = 8.dp))
                    }
                    itemsIndexed(res.tracks) { idx, rawTrack ->
                        val t = rawTrack.copy(liked = rawTrack.id in likedTrackIds || rawTrack.liked)
                        TrackListRow(
                            track = t,
                            artworkUrl = api.artworkUrl(t.artworkId),
                            isCurrent = t.id == currentTrackId,
                            onClick = { onPlayTracks(res.tracks, idx, false) },
                            onToggleLike = { onToggleLike(t) },
                            onMoreClick = { onOpenTrackMenu(t) }
                        )
                    }
                }
            }
        }
    }
}
