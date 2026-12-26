package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Album
import androidx.compose.material.icons.rounded.Favorite
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil.compose.AsyncImage
import com.sonora.music.data.*
import java.util.Calendar

@Composable
fun CoverArt(
    url: String?,
    contentDescription: String,
    modifier: Modifier = Modifier,
    isArtist: Boolean = false
) {
    val shape = if (isArtist) CircleShape else RoundedCornerShape(8.dp)
    Box(
        modifier = modifier
            .clip(shape)
            .background(SpotifyElevated),
        contentAlignment = Alignment.Center
    ) {
        Icon(
            imageVector = if (isArtist) Icons.Rounded.Person else Icons.Rounded.Album,
            contentDescription = null,
            tint = SpotifySubdued.copy(alpha = 0.5f),
            modifier = Modifier.fillMaxSize(0.45f)
        )
        if (!url.isNullOrBlank()) {
            AsyncImage(
                model = url,
                contentDescription = contentDescription,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize()
            )
        }
    }
}

@Composable
fun HomeScreen(
    api: SonoraApi,
    home: HomeResponse?,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onOpenLikes: () -> Unit,
    onPlayTracks: (List<TrackDto>, Int) -> Unit
) {
    val greeting = remember {
        when (Calendar.getInstance().get(Calendar.HOUR_OF_DAY)) {
            in 0..11 -> "Good morning"
            in 12..17 -> "Good afternoon"
            else -> "Good evening"
        }
    }

    val accent = parseHexColor(home?.recentAlbums?.firstOrNull()?.dominantColor, SpotifyGreen)

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    colors = listOf(accent.copy(alpha = 0.28f), SpotifySurface, SpotifySurface),
                    endY = 650f
                )
            ),
        contentPadding = PaddingValues(top = 16.dp, bottom = 140.dp)
    ) {
        item {
            Text(
                text = greeting,
                fontSize = 26.sp,
                fontWeight = FontWeight.Black,
                color = Color.White,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 10.dp)
            )
        }

        // Quick-pick 2-column grid (Liked Songs + 5 recent albums)
        if (home != null) {
            item {
                val quickAlbums = home.recentAlbums.take(5)
                Column(
                    modifier = Modifier.padding(horizontal = 16.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    val tiles = buildList<@Composable RowScope.() -> Unit> {
                        add {
                            Row(
                                modifier = Modifier
                                    .weight(1f)
                                    .height(56.dp)
                                    .clip(RoundedCornerShape(6.dp))
                                    .background(Color.White.copy(alpha = 0.09f))
                                    .clickable { onOpenLikes() },
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Box(
                                    modifier = Modifier
                                        .size(56.dp)
                                        .background(
                                            Brush.linearGradient(
                                                listOf(Color(0xFF450AF5), Color(0xFFC4EFD9))
                                            )
                                        ),
                                    contentAlignment = Alignment.Center
                                ) {
                                    Icon(Icons.Rounded.Favorite, null, tint = Color.White, modifier = Modifier.size(24.dp))
                                }
                                Text(
                                    "Liked Songs",
                                    color = Color.White,
                                    fontWeight = FontWeight.Bold,
                                    fontSize = 13.sp,
                                    maxLines = 2,
                                    overflow = TextOverflow.Ellipsis,
                                    modifier = Modifier.padding(horizontal = 10.dp)
                                )
                            }
                        }
                        quickAlbums.forEach { al ->
                            add {
                                Row(
                                    modifier = Modifier
                                        .weight(1f)
                                        .height(56.dp)
                                        .clip(RoundedCornerShape(6.dp))
                                        .background(Color.White.copy(alpha = 0.09f))
                                        .clickable { onOpenAlbum(al.id) },
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    CoverArt(
                                        url = api.artworkUrl(al.artworkId),
                                        contentDescription = al.title,
                                        modifier = Modifier.size(56.dp)
                                    )
                                    Text(
                                        al.title,
                                        color = Color.White,
                                        fontWeight = FontWeight.Bold,
                                        fontSize = 13.sp,
                                        maxLines = 2,
                                        overflow = TextOverflow.Ellipsis,
                                        modifier = Modifier.padding(horizontal = 10.dp)
                                    )
                                }
                            }
                        }
                    }

                    tiles.chunked(2).forEach { pair ->
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            pair[0](this)
                            if (pair.size > 1) pair[1](this) else Spacer(Modifier.weight(1f))
                        }
                    }
                }
            }

            // Recently Played Shelf
            if (home.recentlyPlayed.isNotEmpty()) {
                item {
                    SectionHeader("Jump back in")
                    LazyRow(
                        contentPadding = PaddingValues(horizontal = 16.dp),
                        horizontalArrangement = Arrangement.spacedBy(14.dp)
                    ) {
                        items(home.recentlyPlayed.indices.toList()) { idx ->
                            val track = home.recentlyPlayed[idx]
                            Column(
                                modifier = Modifier
                                    .width(140.dp)
                                    .clickable { onPlayTracks(home.recentlyPlayed, idx) }
                            ) {
                                CoverArt(
                                    url = api.artworkUrl(track.artworkId),
                                    contentDescription = track.title,
                                    modifier = Modifier.size(140.dp)
                                )
                                Spacer(Modifier.height(8.dp))
                                Text(track.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(track.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                        }
                    }
                }
            }

            // Recently Added Albums Shelf
            if (home.recentAlbums.isNotEmpty()) {
                item {
                    SectionHeader("Recently added albums")
                    LazyRow(
                        contentPadding = PaddingValues(horizontal = 16.dp),
                        horizontalArrangement = Arrangement.spacedBy(14.dp)
                    ) {
                        items(home.recentAlbums) { al ->
                            Column(
                                modifier = Modifier
                                    .width(150.dp)
                                    .clickable { onOpenAlbum(al.id) }
                            ) {
                                CoverArt(
                                    url = api.artworkUrl(al.artworkId),
                                    contentDescription = al.title,
                                    modifier = Modifier.size(150.dp)
                                )
                                Spacer(Modifier.height(8.dp))
                                Text(al.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(al.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                        }
                    }
                }
            }

            // Artists Shelf
            if (home.artists.isNotEmpty()) {
                item {
                    SectionHeader("Your artists")
                    LazyRow(
                        contentPadding = PaddingValues(horizontal = 16.dp),
                        horizontalArrangement = Arrangement.spacedBy(14.dp)
                    ) {
                        items(home.artists) { ar ->
                            Column(
                                modifier = Modifier
                                    .width(126.dp)
                                    .clickable { onOpenArtist(ar.id) },
                                horizontalAlignment = Alignment.CenterHorizontally
                            ) {
                                CoverArt(
                                    url = api.artworkUrl(ar.artworkId),
                                    contentDescription = ar.name,
                                    modifier = Modifier.size(120.dp),
                                    isArtist = true
                                )
                                Spacer(Modifier.height(8.dp))
                                Text(ar.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun SectionHeader(title: String) {
    Text(
        text = title,
        fontSize = 20.sp,
        fontWeight = FontWeight.Bold,
        color = Color.White,
        modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 24.dp, bottom = 12.dp)
    )
}
