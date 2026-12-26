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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.sonora.music.data.SearchResponse
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.TrackDto
import kotlinx.coroutines.delay

@Composable
fun SearchScreen(
    api: SonoraApi,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int) -> Unit
) {
    var query by remember { mutableStateOf("") }
    var results by remember { mutableStateOf<SearchResponse?>(null) }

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
            placeholder = { Text("Songs, artists, or albums", color = Color(0xFF555555)) },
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
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Text("Search your entire personal library", color = SpotifySubdued, fontSize = 14.sp)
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

                if (res.tracks.isNotEmpty()) {
                    item {
                        Text("Songs", fontWeight = FontWeight.Bold, fontSize = 16.sp, color = Color.White, modifier = Modifier.padding(vertical = 8.dp))
                    }
                    itemsIndexed(res.tracks) { idx, t ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onPlayTracks(res.tracks, idx) }
                                .padding(vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            CoverArt(api.artworkUrl(t.artworkId), t.title, Modifier.size(48.dp))
                            Spacer(Modifier.width(12.dp))
                            Column(Modifier.weight(1f)) {
                                Text(t.title, color = Color.White, fontWeight = FontWeight.Medium, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text("${t.artistName} • ${t.format.uppercase()}", color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                        }
                    }
                }
            }
        }
    }
}
