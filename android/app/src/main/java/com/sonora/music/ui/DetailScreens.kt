package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Favorite
import androidx.compose.material.icons.rounded.FavoriteBorder
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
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
fun AlbumDetailScreen(
    api: SonoraApi,
    albumId: String,
    currentTrackId: String?,
    onBack: () -> Unit,
    onOpenArtist: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int) -> Unit,
    onToggleLike: (TrackDto) -> Unit
) {
    var detail by remember { mutableStateOf<AlbumDetailResponse?>(null) }

    LaunchedEffect(albumId) {
        runCatching { detail = api.album(albumId) }
    }

    val d = detail
    val bg = parseHexColor(d?.album?.dominantColor, Color(0xFF284B63))

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface),
        contentPadding = PaddingValues(bottom = 140.dp)
    ) {
        item {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .background(Brush.verticalGradient(listOf(bg.copy(alpha = 0.8f), SpotifySurface)))
                    .padding(16.dp)
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                if (d != null) {
                    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                        CoverArt(api.artworkUrl(d.album.artworkId), d.album.title, Modifier.size(220.dp))
                    }
                    Spacer(Modifier.height(18.dp))
                    Text(d.album.title, fontSize = 24.sp, fontWeight = FontWeight.Black, color = Color.White)
                    Spacer(Modifier.height(4.dp))
                    Text(
                        d.album.artistName,
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Bold,
                        color = SpotifySubdued,
                        modifier = Modifier.clickable { onOpenArtist(d.album.artistId) }
                    )
                    Text(
                        "Album${if (d.album.year > 0) " • ${d.album.year}" else ""} • ${d.tracks.size} songs",
                        fontSize = 12.sp,
                        color = SpotifySubdued,
                        modifier = Modifier.padding(top = 2.dp)
                    )
                    Spacer(Modifier.height(14.dp))
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                        Box(
                            modifier = Modifier
                                .size(54.dp)
                                .clip(CircleShape)
                                .background(SpotifyGreen)
                                .clickable { if (d.tracks.isNotEmpty()) onPlayTracks(d.tracks, 0) },
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                        }
                    }
                }
            }
        }

        if (d != null) {
            itemsIndexed(d.tracks) { idx, t ->
                TrackListRow(
                    track = t,
                    artworkUrl = null,
                    isCurrent = t.id == currentTrackId,
                    onClick = { onPlayTracks(d.tracks, idx) },
                    onToggleLike = { onToggleLike(t) }
                )
            }
        }
    }
}

@Composable
fun ArtistDetailScreen(
    api: SonoraApi,
    artistId: String,
    currentTrackId: String?,
    onBack: () -> Unit,
    onOpenAlbum: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int) -> Unit,
    onToggleLike: (TrackDto) -> Unit
) {
    var detail by remember { mutableStateOf<ArtistDetailResponse?>(null) }

    LaunchedEffect(artistId) {
        runCatching { detail = api.artist(artistId) }
    }

    val d = detail
    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface),
        contentPadding = PaddingValues(bottom = 140.dp)
    ) {
        item {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .background(Brush.verticalGradient(listOf(Color(0xFF2E3B4E), SpotifySurface)))
                    .padding(16.dp)
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                if (d != null) {
                    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                        CoverArt(api.artworkUrl(d.artist.artworkId), d.artist.name, Modifier.size(170.dp), isArtist = true)
                    }
                    Spacer(Modifier.height(14.dp))
                    Text(d.artist.name, fontSize = 28.sp, fontWeight = FontWeight.Black, color = Color.White)
                    Text("${d.artist.albumCount} albums • ${d.artist.trackCount} songs", fontSize = 13.sp, color = SpotifySubdued)
                }
            }
        }

        if (d != null) {
            if (d.tracks.isNotEmpty()) {
                item {
                    Text("Popular", fontSize = 18.sp, fontWeight = FontWeight.Bold, color = Color.White, modifier = Modifier.padding(16.dp))
                }
                itemsIndexed(d.tracks.take(8)) { idx, t ->
                    TrackListRow(
                        track = t,
                        artworkUrl = api.artworkUrl(t.artworkId),
                        isCurrent = t.id == currentTrackId,
                        onClick = { onPlayTracks(d.tracks, idx) },
                        onToggleLike = { onToggleLike(t) }
                    )
                }
            }
            if (d.albums.isNotEmpty()) {
                item {
                    Text("Discography", fontSize = 18.sp, fontWeight = FontWeight.Bold, color = Color.White, modifier = Modifier.padding(16.dp))
                    LazyRow(
                        contentPadding = PaddingValues(horizontal = 16.dp),
                        horizontalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        items(d.albums) { al ->
                            Column(
                                modifier = Modifier
                                    .width(140.dp)
                                    .clickable { onOpenAlbum(al.id) }
                            ) {
                                CoverArt(api.artworkUrl(al.artworkId), al.title, Modifier.size(140.dp))
                                Spacer(Modifier.height(6.dp))
                                Text(al.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(if (al.year > 0) "${al.year}" else "Album", color = SpotifySubdued, fontSize = 12.sp)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun TrackCollectionScreen(
    api: SonoraApi,
    title: String,
    subtitle: String,
    headerColor: Color,
    tracks: List<TrackDto>,
    currentTrackId: String?,
    onBack: () -> Unit,
    onPlayTracks: (List<TrackDto>, Int) -> Unit,
    onToggleLike: (TrackDto) -> Unit
) {
    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface),
        contentPadding = PaddingValues(bottom = 140.dp)
    ) {
        item {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .background(Brush.verticalGradient(listOf(headerColor, SpotifySurface)))
                    .padding(16.dp)
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                Spacer(Modifier.height(10.dp))
                Text(title, fontSize = 30.sp, fontWeight = FontWeight.Black, color = Color.White)
                Text(subtitle, fontSize = 13.sp, color = SpotifySubdued, modifier = Modifier.padding(top = 4.dp))
                Spacer(Modifier.height(14.dp))
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    Box(
                        modifier = Modifier
                            .size(54.dp)
                            .clip(CircleShape)
                            .background(SpotifyGreen)
                            .clickable { if (tracks.isNotEmpty()) onPlayTracks(tracks, 0) },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                    }
                }
            }
        }
        itemsIndexed(tracks) { idx, t ->
            TrackListRow(
                track = t,
                artworkUrl = api.artworkUrl(t.artworkId),
                isCurrent = t.id == currentTrackId,
                onClick = { onPlayTracks(tracks, idx) },
                onToggleLike = { onToggleLike(t) }
            )
        }
    }
}

@Composable
fun TrackListRow(
    track: TrackDto,
    artworkUrl: String?,
    isCurrent: Boolean,
    onClick: () -> Unit,
    onToggleLike: () -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable { onClick() }
            .padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (artworkUrl != null) {
            CoverArt(artworkUrl, track.title, Modifier.size(46.dp))
            Spacer(Modifier.width(12.dp))
        }
        Column(Modifier.weight(1f)) {
            Text(
                track.title,
                color = if (isCurrent) SpotifyGreen else Color.White,
                fontWeight = if (isCurrent) FontWeight.Bold else FontWeight.Medium,
                fontSize = 15.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
            Text(
                "${track.artistName} • ${track.format.uppercase()}",
                color = SpotifySubdued,
                fontSize = 12.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
        }
        IconButton(onClick = onToggleLike) {
            Icon(
                imageVector = if (track.liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder,
                contentDescription = "Like",
                tint = if (track.liked) SpotifyGreen else SpotifySubdued,
                modifier = Modifier.size(20.dp)
            )
        }
    }
}
