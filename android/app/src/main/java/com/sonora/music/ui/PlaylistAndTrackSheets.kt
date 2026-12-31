package com.sonora.music.ui

import android.content.Intent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.PlaylistAdd
import androidx.compose.material.icons.automirrored.rounded.QueueMusic
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil.compose.AsyncImage
import com.sonora.music.data.PlaylistDto
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.TrackDto

@Composable
fun PlaylistMosaicArt(
    api: SonoraApi,
    artIds: List<String>,
    modifier: Modifier = Modifier
) {
    val distinct = artIds.filter { it.isNotBlank() }.distinct().take(4)
    Box(
        modifier = modifier
            .clip(RoundedCornerShape(8.dp))
            .background(SpotifyElevated),
        contentAlignment = Alignment.Center
    ) {
        when {
            distinct.size >= 4 -> {
                Column(Modifier.fillMaxSize()) {
                    Row(Modifier.weight(1f).fillMaxWidth()) {
                        AsyncImage(
                            model = api.artworkUrl(distinct[0]),
                            contentDescription = null,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier.weight(1f).fillMaxHeight()
                        )
                        AsyncImage(
                            model = api.artworkUrl(distinct[1]),
                            contentDescription = null,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier.weight(1f).fillMaxHeight()
                        )
                    }
                    Row(Modifier.weight(1f).fillMaxWidth()) {
                        AsyncImage(
                            model = api.artworkUrl(distinct[2]),
                            contentDescription = null,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier.weight(1f).fillMaxHeight()
                        )
                        AsyncImage(
                            model = api.artworkUrl(distinct[3]),
                            contentDescription = null,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier.weight(1f).fillMaxHeight()
                        )
                    }
                }
            }
            distinct.isNotEmpty() -> {
                AsyncImage(
                    model = api.artworkUrl(distinct.first()),
                    contentDescription = null,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.fillMaxSize()
                )
            }
            else -> {
                Icon(
                    Icons.Rounded.QueueMusic,
                    contentDescription = null,
                    tint = SpotifySubdued.copy(alpha = 0.6f),
                    modifier = Modifier.fillMaxSize(0.45f)
                )
            }
        }
    }
}

@Composable
fun PlaylistEditorDialog(
    initialName: String = "",
    initialDescription: String = "",
    title: String = "Create Playlist",
    confirmLabel: String = "Create",
    onDismiss: () -> Unit,
    onConfirm: (String, String, onError: (String) -> Unit) -> Unit
) {
    var name by remember { mutableStateOf(initialName) }
    var description by remember { mutableStateOf(initialDescription) }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }

    AlertDialog(
        onDismissRequest = { if (!saving) onDismiss() },
        containerColor = SpotifyElevated,
        title = { Text(title, color = Color.White, fontWeight = FontWeight.Bold) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                if (error != null) {
                    Text(error!!, color = SpotifyDanger, fontSize = 12.sp)
                }
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("Playlist name") },
                    placeholder = { Text("e.g. Road Trip Mix") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = description,
                    onValueChange = { description = it },
                    label = { Text("Description (optional)") },
                    maxLines = 3,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        },
        confirmButton = {
            TextButton(
                enabled = !saving && name.trim().isNotEmpty(),
                onClick = {
                    saving = true
                    error = null
                    onConfirm(name.trim(), description.trim()) { msg ->
                        error = msg
                        saving = false
                    }
                }
            ) {
                Text(
                    if (saving) "Saving..." else confirmLabel,
                    color = SpotifyGreen,
                    fontWeight = FontWeight.Bold
                )
            }
        },
        dismissButton = {
            TextButton(enabled = !saving, onClick = onDismiss) {
                Text("Cancel", color = SpotifySubdued)
            }
        }
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AddToPlaylistSheet(
    api: SonoraApi,
    track: TrackDto,
    playlists: List<PlaylistDto>,
    onDismiss: () -> Unit,
    onCreateNewPlaylist: () -> Unit,
    onSelectPlaylist: (PlaylistDto) -> Unit
) {
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = SpotifyElevated,
        dragHandle = { BottomSheetDefaults.DragHandle(color = SpotifySubdued.copy(alpha = 0.4f)) }
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .padding(horizontal = 16.dp, vertical = 8.dp)
        ) {
            Text(
                "Add to Playlist",
                color = Color.White,
                fontWeight = FontWeight.Black,
                fontSize = 18.sp
            )
            Text(
                "${track.title} • ${track.artistName}",
                color = SpotifySubdued,
                fontSize = 12.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.padding(top = 2.dp, bottom = 12.dp)
            )

            // Quick "New Playlist" button at top (just like Spotify)
            Button(
                onClick = onCreateNewPlaylist,
                colors = ButtonDefaults.buttonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                shape = CircleShape,
                modifier = Modifier.fillMaxWidth()
            ) {
                Icon(Icons.Rounded.Add, null, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(6.dp))
                Text("New Playlist", fontWeight = FontWeight.Bold)
            }

            Spacer(Modifier.height(12.dp))

            if (playlists.isEmpty()) {
                Text(
                    "No playlists yet — create your first one above.",
                    color = SpotifySubdued,
                    fontSize = 13.sp,
                    modifier = Modifier.padding(vertical = 20.dp)
                )
            } else {
                LazyColumn(
                    modifier = Modifier.heightIn(max = 360.dp),
                    contentPadding = PaddingValues(bottom = 16.dp)
                ) {
                    items(playlists, key = { it.id }) { pl ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { onSelectPlaylist(pl) }
                                .padding(vertical = 10.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            PlaylistMosaicArt(api, pl.coverArtIds, Modifier.size(48.dp))
                            Spacer(Modifier.width(12.dp))
                            Column(Modifier.weight(1f)) {
                                Text(pl.name, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text("${pl.trackCount} songs", color = SpotifySubdued, fontSize = 12.sp)
                            }
                            Icon(Icons.Rounded.AddCircleOutline, null, tint = SpotifySubdued)
                        }
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TrackActionSheet(
    api: SonoraApi,
    track: TrackDto,
    canManagePlaylists: Boolean = true,
    onDismiss: () -> Unit,
    onToggleLike: () -> Unit,
    onAddToPlaylist: () -> Unit,
    onPlayNext: () -> Unit,
    onAddToQueue: () -> Unit,
    onGoToAlbum: (() -> Unit)? = null,
    onGoToArtist: (() -> Unit)? = null,
    onRemoveFromPlaylist: (() -> Unit)? = null
) {
    val context = LocalContext.current

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = SpotifyElevated,
        dragHandle = { BottomSheetDefaults.DragHandle(color = SpotifySubdued.copy(alpha = 0.4f)) }
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .padding(bottom = 16.dp)
        ) {
            // Track Header
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 20.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                CoverArt(api.artworkUrl(track.artworkId), track.title, Modifier.size(52.dp))
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(track.title, color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(
                        "${track.artistName}${if (track.albumTitle.isNotBlank()) " • ${track.albumTitle}" else ""}",
                        color = SpotifySubdued,
                        fontSize = 13.sp,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
            }

            HorizontalDivider(color = Color.White.copy(alpha = 0.08f), modifier = Modifier.padding(vertical = 8.dp))

            SheetActionRow(
                icon = if (track.liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder,
                label = if (track.liked) "Remove from Liked Songs" else "Add to Liked Songs",
                iconTint = if (track.liked) SpotifyGreen else Color.White,
                onClick = {
                    onDismiss()
                    onToggleLike()
                }
            )
            if (canManagePlaylists) {
                SheetActionRow(
                    icon = Icons.AutoMirrored.Rounded.PlaylistAdd,
                    label = "Add to Playlist",
                    onClick = {
                        onDismiss()
                        onAddToPlaylist()
                    }
                )
            }
            if (onRemoveFromPlaylist != null) {
                SheetActionRow(
                    icon = Icons.Rounded.RemoveCircleOutline,
                    label = "Remove from this Playlist",
                    iconTint = SpotifyDanger,
                    onClick = {
                        onDismiss()
                        onRemoveFromPlaylist()
                    }
                )
            }
            SheetActionRow(
                icon = Icons.Rounded.QueuePlayNext,
                label = "Play Next",
                onClick = {
                    onDismiss()
                    onPlayNext()
                }
            )
            SheetActionRow(
                icon = Icons.AutoMirrored.Rounded.QueueMusic,
                label = "Add to Queue",
                onClick = {
                    onDismiss()
                    onAddToQueue()
                }
            )
            if (onGoToAlbum != null && track.albumId.isNotBlank()) {
                SheetActionRow(
                    icon = Icons.Rounded.Album,
                    label = "Go to Album",
                    onClick = {
                        onDismiss()
                        onGoToAlbum()
                    }
                )
            }
            if (onGoToArtist != null && track.artistId.isNotBlank()) {
                SheetActionRow(
                    icon = Icons.Rounded.Person,
                    label = "Go to Artist",
                    onClick = {
                        onDismiss()
                        onGoToArtist()
                    }
                )
            }
            SheetActionRow(
                icon = Icons.Rounded.Share,
                label = "Share Track Info",
                onClick = {
                    onDismiss()
                    val text = "Listening to \"${track.title}\" by ${track.artistName}" +
                        if (track.albumTitle.isNotBlank()) " (${track.albumTitle})" else ""
                    val intent = Intent(Intent.ACTION_SEND).apply {
                        type = "text/plain"
                        putExtra(Intent.EXTRA_TEXT, text)
                    }
                    runCatching {
                        context.startActivity(Intent.createChooser(intent, "Share Track"))
                    }
                }
            )
        }
    }
}

@Composable
private fun SheetActionRow(
    icon: ImageVector,
    label: String,
    iconTint: Color = Color.White,
    onClick: () -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable { onClick() }
            .padding(horizontal = 20.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(icon, contentDescription = null, tint = iconTint, modifier = Modifier.size(22.dp))
        Spacer(Modifier.width(16.dp))
        Text(label, color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.Medium)
    }
}
