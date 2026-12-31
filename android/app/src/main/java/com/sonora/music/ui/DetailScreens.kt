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
fun AlbumDetailScreen(
    api: SonoraApi,
    albumId: String,
    currentTrackId: String?,
    likedTrackIds: Set<String>,
    onBack: () -> Unit,
    onOpenArtist: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int, Boolean) -> Unit,
    onToggleLike: (TrackDto) -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit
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
                        buildString {
                            append("Album")
                            if (d.album.year > 0) append(" • ${d.album.year}")
                            if (d.album.genre.isNotBlank()) append(" • ${d.album.genre}")
                            append(" • ${d.tracks.size} songs")
                        },
                        fontSize = 12.sp,
                        color = SpotifySubdued,
                        modifier = Modifier.padding(top = 2.dp)
                    )
                    Spacer(Modifier.height(14.dp))
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.End,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        IconButton(
                            onClick = {
                                if (d.tracks.isNotEmpty()) {
                                    onPlayTracks(d.tracks, d.tracks.indices.random(), true)
                                }
                            }
                        ) {
                            Icon(Icons.Rounded.Shuffle, "Shuffle", tint = SpotifySubdued, modifier = Modifier.size(26.dp))
                        }
                        Spacer(Modifier.width(8.dp))
                        Box(
                            modifier = Modifier
                                .size(54.dp)
                                .clip(CircleShape)
                                .background(SpotifyGreen)
                                .clickable { if (d.tracks.isNotEmpty()) onPlayTracks(d.tracks, 0, false) },
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                        }
                    }
                }
            }
        }

        if (d != null) {
            itemsIndexed(d.tracks) { idx, rawTrack ->
                val t = rawTrack.copy(liked = rawTrack.id in likedTrackIds || rawTrack.liked)
                TrackListRow(
                    track = t,
                    artworkUrl = null,
                    trackNumber = t.trackNumber.takeIf { it > 0 },
                    isCurrent = t.id == currentTrackId,
                    onClick = { onPlayTracks(d.tracks, idx, false) },
                    onToggleLike = { onToggleLike(t) },
                    onMoreClick = { onOpenTrackMenu(t) }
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
    likedTrackIds: Set<String>,
    onBack: () -> Unit,
    onOpenAlbum: (String) -> Unit,
    onPlayTracks: (List<TrackDto>, Int, Boolean) -> Unit,
    onToggleLike: (TrackDto) -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit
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
                    if (d.tracks.isNotEmpty()) {
                        Spacer(Modifier.height(12.dp))
                        Row(
                            Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.End,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            IconButton(
                                onClick = { onPlayTracks(d.tracks, d.tracks.indices.random(), true) }
                            ) {
                                Icon(Icons.Rounded.Shuffle, "Shuffle", tint = SpotifySubdued, modifier = Modifier.size(26.dp))
                            }
                            Spacer(Modifier.width(8.dp))
                            Box(
                                modifier = Modifier
                                    .size(54.dp)
                                    .clip(CircleShape)
                                    .background(SpotifyGreen)
                                    .clickable { onPlayTracks(d.tracks, 0, false) },
                                contentAlignment = Alignment.Center
                            ) {
                                Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                            }
                        }
                    }
                }
            }
        }

        if (d != null) {
            if (d.tracks.isNotEmpty()) {
                item {
                    Text("Popular", fontSize = 18.sp, fontWeight = FontWeight.Bold, color = Color.White, modifier = Modifier.padding(16.dp))
                }
                itemsIndexed(d.tracks.take(10)) { idx, rawTrack ->
                    val t = rawTrack.copy(liked = rawTrack.id in likedTrackIds || rawTrack.liked)
                    TrackListRow(
                        track = t,
                        artworkUrl = api.artworkUrl(t.artworkId),
                        isCurrent = t.id == currentTrackId,
                        onClick = { onPlayTracks(d.tracks, idx, false) },
                        onToggleLike = { onToggleLike(t) },
                        onMoreClick = { onOpenTrackMenu(t) }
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
fun PlaylistDetailScreen(
    api: SonoraApi,
    detail: PlaylistDetailResponse,
    currentTrackId: String?,
    likedTrackIds: Set<String>,
    canManagePlaylists: Boolean,
    onBack: () -> Unit,
    onPlayTracks: (List<TrackDto>, Int, Boolean) -> Unit,
    onToggleLike: (TrackDto) -> Unit,
    onEditPlaylist: () -> Unit,
    onDeletePlaylist: () -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit
) {
    val pl = detail.playlist
    val tracks = detail.tracks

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
                    .background(Brush.verticalGradient(listOf(Color(0xFF1E3A5F), SpotifySurface)))
                    .padding(16.dp)
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                    }
                    if (canManagePlaylists) {
                        Row {
                            IconButton(onClick = onEditPlaylist) {
                                Icon(Icons.Rounded.Edit, "Edit Playlist", tint = Color.White)
                            }
                            IconButton(onClick = onDeletePlaylist) {
                                Icon(Icons.Rounded.DeleteOutline, "Delete Playlist", tint = SpotifyDanger)
                            }
                        }
                    }
                }
                Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                    PlaylistMosaicArt(api, pl.coverArtIds, Modifier.size(200.dp))
                }
                Spacer(Modifier.height(16.dp))
                Text(pl.name, fontSize = 26.sp, fontWeight = FontWeight.Black, color = Color.White)
                if (pl.description.isNotBlank()) {
                    Text(pl.description, fontSize = 13.sp, color = Color.White.copy(alpha = 0.8f), modifier = Modifier.padding(top = 4.dp))
                }
                Text(
                    "${tracks.size} songs • ${formatTotalTime(pl.totalDuration)}",
                    fontSize = 12.sp,
                    color = SpotifySubdued,
                    modifier = Modifier.padding(top = 4.dp)
                )
                Spacer(Modifier.height(14.dp))
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.End,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    IconButton(
                        enabled = tracks.isNotEmpty(),
                        onClick = { onPlayTracks(tracks, tracks.indices.random(), true) }
                    ) {
                        Icon(Icons.Rounded.Shuffle, "Shuffle", tint = SpotifySubdued, modifier = Modifier.size(26.dp))
                    }
                    Spacer(Modifier.width(8.dp))
                    Box(
                        modifier = Modifier
                            .size(54.dp)
                            .clip(CircleShape)
                            .background(if (tracks.isNotEmpty()) SpotifyGreen else SpotifyElevated)
                            .clickable(enabled = tracks.isNotEmpty()) { onPlayTracks(tracks, 0, false) },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                    }
                }
            }
        }

        if (tracks.isEmpty()) {
            item {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(32.dp),
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {
                    Icon(Icons.Rounded.MusicNote, null, tint = SpotifySubdued, modifier = Modifier.size(38.dp))
                    Spacer(Modifier.height(8.dp))
                    Text("This playlist is empty", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                    Text(
                        "Tap the ⋮ menu on any song to add it here.",
                        color = SpotifySubdued,
                        fontSize = 13.sp,
                        modifier = Modifier.padding(top = 4.dp)
                    )
                }
            }
        } else {
            itemsIndexed(tracks) { idx, rawTrack ->
                val t = rawTrack.copy(liked = rawTrack.id in likedTrackIds || rawTrack.liked)
                TrackListRow(
                    track = t,
                    artworkUrl = api.artworkUrl(t.artworkId),
                    isCurrent = t.id == currentTrackId,
                    onClick = { onPlayTracks(tracks, idx, false) },
                    onToggleLike = { onToggleLike(t) },
                    onMoreClick = { onOpenTrackMenu(t) }
                )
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
    likedTrackIds: Set<String>,
    onBack: () -> Unit,
    onPlayTracks: (List<TrackDto>, Int, Boolean) -> Unit,
    onToggleLike: (TrackDto) -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit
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
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.End,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    IconButton(
                        enabled = tracks.isNotEmpty(),
                        onClick = { onPlayTracks(tracks, tracks.indices.random(), true) }
                    ) {
                        Icon(Icons.Rounded.Shuffle, "Shuffle", tint = SpotifySubdued, modifier = Modifier.size(26.dp))
                    }
                    Spacer(Modifier.width(8.dp))
                    Box(
                        modifier = Modifier
                            .size(54.dp)
                            .clip(CircleShape)
                            .background(if (tracks.isNotEmpty()) SpotifyGreen else SpotifyElevated)
                            .clickable(enabled = tracks.isNotEmpty()) { onPlayTracks(tracks, 0, false) },
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(Icons.Rounded.PlayArrow, "Play", tint = Color.Black, modifier = Modifier.size(32.dp))
                    }
                }
            }
        }
        itemsIndexed(tracks) { idx, rawTrack ->
            val t = rawTrack.copy(liked = rawTrack.id in likedTrackIds || rawTrack.liked)
            TrackListRow(
                track = t,
                artworkUrl = api.artworkUrl(t.artworkId),
                isCurrent = t.id == currentTrackId,
                onClick = { onPlayTracks(tracks, idx, false) },
                onToggleLike = { onToggleLike(t) },
                onMoreClick = { onOpenTrackMenu(t) }
            )
        }
    }
}

@Composable
fun GenreDetailScreen(
    api: SonoraApi,
    genre: String,
    onBack: () -> Unit,
    onOpenAlbum: (String) -> Unit
) {
    var albums by remember { mutableStateOf<List<AlbumDto>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }

    LaunchedEffect(genre) {
        loading = true
        runCatching { albums = api.albums(sort = "title", genre = genre).albums }
        loading = false
    }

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
                    .background(Brush.verticalGradient(listOf(SpotifyGreen.copy(alpha = 0.35f), SpotifySurface)))
                    .padding(16.dp)
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                Text("GENRE", color = SpotifyGreen, fontSize = 11.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.sp)
                Text(genre, color = Color.White, fontSize = 30.sp, fontWeight = FontWeight.Black)
                Text("${albums.size} albums", color = SpotifySubdued, fontSize = 13.sp)
            }
        }
        if (loading) {
            item {
                Box(Modifier.fillMaxWidth().padding(32.dp), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator(color = SpotifyGreen)
                }
            }
        } else {
            items(albums.chunked(2)) { pair ->
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp, vertical = 8.dp),
                    horizontalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    pair.forEach { al ->
                        Column(
                            modifier = Modifier
                                .weight(1f)
                                .clickable { onOpenAlbum(al.id) }
                        ) {
                            CoverArt(api.artworkUrl(al.artworkId), al.title, Modifier.fillMaxWidth().aspectRatio(1f))
                            Spacer(Modifier.height(6.dp))
                            Text(al.title, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text(al.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                    }
                    if (pair.size == 1) Spacer(Modifier.weight(1f))
                }
            }
        }
    }
}

@Composable
fun TrackListRow(
    track: TrackDto,
    artworkUrl: String?,
    trackNumber: Int? = null,
    isCurrent: Boolean,
    onClick: () -> Unit,
    onToggleLike: () -> Unit,
    onMoreClick: () -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable { onClick() }
            .padding(start = 16.dp, end = 6.dp, top = 8.dp, bottom = 8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (artworkUrl != null) {
            CoverArt(artworkUrl, track.title, Modifier.size(46.dp))
            Spacer(Modifier.width(12.dp))
        } else if (trackNumber != null) {
            Text(
                "$trackNumber",
                color = if (isCurrent) SpotifyGreen else SpotifySubdued,
                fontSize = 13.sp,
                fontWeight = if (isCurrent) FontWeight.Bold else FontWeight.Normal,
                modifier = Modifier.width(28.dp)
            )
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
                buildString {
                    append(track.artistName)
                    if (track.format.isNotBlank()) append(" • ${track.format.uppercase()}")
                    if (track.duration > 0) append(" • ${formatDurationSec(track.duration)}")
                },
                color = SpotifySubdued,
                fontSize = 12.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
        }
        IconButton(onClick = onToggleLike, modifier = Modifier.size(38.dp)) {
            Icon(
                imageVector = if (track.liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder,
                contentDescription = "Like",
                tint = if (track.liked) SpotifyGreen else SpotifySubdued,
                modifier = Modifier.size(20.dp)
            )
        }
        IconButton(onClick = onMoreClick, modifier = Modifier.size(38.dp)) {
            Icon(
                imageVector = Icons.Rounded.MoreVert,
                contentDescription = "Track options",
                tint = SpotifySubdued,
                modifier = Modifier.size(20.dp)
            )
        }
    }
}
