package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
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
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.media3.common.Player
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.TrackDto
import com.sonora.music.playback.PlaybackUiState

@Composable
fun MiniPlayerBar(
    api: SonoraApi,
    state: PlaybackUiState,
    liked: Boolean,
    onTogglePlay: () -> Unit,
    onToggleLike: () -> Unit,
    onOpenNowPlaying: () -> Unit
) {
    val track = state.currentTrack ?: return
    val bg = parseHexColor(track.dominantColor, SpotifyElevated)
    val progress = if (state.durationMs > 0) {
        (state.positionMs.toFloat() / state.durationMs.toFloat()).coerceIn(0f, 1f)
    } else 0f

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 8.dp, vertical = 4.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(bg.copy(alpha = 0.35f))
            .background(SpotifyCard.copy(alpha = 0.85f))
            .clickable { onOpenNowPlaying() }
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(start = 10.dp, end = 4.dp, top = 8.dp, bottom = 8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            CoverArt(api.artworkUrl(track.artworkId), track.title, Modifier.size(44.dp))
            Spacer(Modifier.width(10.dp))
            Column(Modifier.weight(1f)) {
                Text(track.title, color = Color.White, fontWeight = FontWeight.Bold, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(track.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            IconButton(onClick = onToggleLike, modifier = Modifier.size(40.dp)) {
                Icon(
                    imageVector = if (liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder,
                    contentDescription = "Like",
                    tint = if (liked) SpotifyGreen else Color.White.copy(alpha = 0.85f),
                    modifier = Modifier.size(22.dp)
                )
            }
            IconButton(onClick = onTogglePlay, modifier = Modifier.size(42.dp)) {
                Icon(
                    imageVector = if (state.isPlaying) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,
                    contentDescription = "Play/Pause",
                    tint = Color.White,
                    modifier = Modifier.size(28.dp)
                )
            }
        }
        LinearProgressIndicator(
            progress = { progress },
            modifier = Modifier
                .fillMaxWidth()
                .height(2.dp),
            color = Color.White,
            trackColor = Color.White.copy(alpha = 0.2f)
        )
    }
}

@Composable
fun NowPlayingScreen(
    api: SonoraApi,
    state: PlaybackUiState,
    liked: Boolean,
    canManagePlaylists: Boolean,
    onDismiss: () -> Unit,
    onTogglePlay: () -> Unit,
    onNext: () -> Unit,
    onPrev: () -> Unit,
    onSeek: (Long) -> Unit,
    onToggleShuffle: () -> Unit,
    onCycleRepeat: () -> Unit,
    onToggleLike: () -> Unit,
    onAddToPlaylist: (TrackDto) -> Unit,
    onOpenTrackMenu: (TrackDto) -> Unit,
    onOpenAlbum: (String) -> Unit,
    onOpenArtist: (String) -> Unit,
    onJumpToQueue: (Int) -> Unit,
    onRemoveFromQueue: (Int) -> Unit,
    onClearUpcomingQueue: () -> Unit,
    onSetSleepTimerMinutes: (Int) -> Unit,
    onSetSleepAtEndOfTrack: (Boolean) -> Unit
) {
    val track = state.currentTrack ?: return
    val bg = parseHexColor(track.dominantColor, Color(0xFF284B63))

    var showQueueSheet by remember { mutableStateOf(false) }
    var showLyricsSheet by remember { mutableStateOf(false) }
    var showSleepTimerSheet by remember { mutableStateOf(false) }
    var showAudioInfoDialog by remember { mutableStateOf(false) }

    val sleepActive = state.sleepTimerRemainingSec > 0 || state.sleepAtEndOfTrack

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(Brush.verticalGradient(listOf(bg.copy(alpha = 0.9f), Color(0xFF121212), SpotifyBlack)))
            .statusBarsPadding()
            .navigationBarsPadding()
            .padding(horizontal = 24.dp, vertical = 12.dp),
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        // Header
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            IconButton(onClick = onDismiss) {
                Icon(Icons.Rounded.KeyboardArrowDown, "Close", tint = Color.White, modifier = Modifier.size(30.dp))
            }
            Column(
                horizontalAlignment = Alignment.CenterHorizontally,
                modifier = Modifier
                    .weight(1f)
                    .clickable(enabled = track.albumId.isNotBlank()) {
                        onDismiss()
                        onOpenAlbum(track.albumId)
                    }
                    .padding(horizontal = 8.dp)
            ) {
                Text("PLAYING FROM LIBRARY", fontSize = 10.sp, letterSpacing = 1.sp, color = Color.White.copy(alpha = 0.7f))
                Text(track.albumTitle.ifBlank { "Sonora" }, fontSize = 13.sp, fontWeight = FontWeight.Bold, color = Color.White, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            IconButton(onClick = { onOpenTrackMenu(track) }) {
                Icon(Icons.Rounded.MoreVert, "Track options", tint = Color.White)
            }
        }

        Spacer(Modifier.weight(1f))

        // Large Album Art
        CoverArt(
            url = api.artworkUrl(track.artworkId),
            contentDescription = track.title,
            modifier = Modifier
                .fillMaxWidth()
                .aspectRatio(1f)
        )

        Spacer(Modifier.height(14.dp))

        // Audio quality/spec pill
        val specLabel = buildString {
            append(track.format.uppercase().ifBlank { "AUDIO" })
            if (track.bitDepth > 0 && track.sampleRate > 0) {
                append(" • ${track.bitDepth}-bit / ${track.sampleRate / 1000.0} kHz")
            } else if (track.bitrate > 0) {
                append(" • ${track.bitrate} kbps")
            }
        }
        Box(
            modifier = Modifier
                .clip(CircleShape)
                .background(Color.White.copy(alpha = 0.12f))
                .clickable { showAudioInfoDialog = true }
                .padding(horizontal = 12.dp, vertical = 4.dp)
        ) {
            Text(specLabel, color = Color.White.copy(alpha = 0.9f), fontSize = 11.sp, fontWeight = FontWeight.SemiBold)
        }

        Spacer(Modifier.weight(1f))

        // Title + Artist + Add to Playlist + Like
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(Modifier.weight(1f)) {
                Text(track.title, fontSize = 22.sp, fontWeight = FontWeight.Black, color = Color.White, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(
                    track.artistName,
                    fontSize = 15.sp,
                    color = Color.White.copy(alpha = 0.78f),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.clickable(enabled = track.artistId.isNotBlank()) {
                        onDismiss()
                        onOpenArtist(track.artistId)
                    }
                )
            }
            if (canManagePlaylists) {
                IconButton(onClick = { onAddToPlaylist(track) }) {
                    Icon(
                        imageVector = Icons.AutoMirrored.Rounded.PlaylistAdd,
                        contentDescription = "Add to playlist",
                        tint = Color.White,
                        modifier = Modifier.size(26.dp)
                    )
                }
            }
            IconButton(onClick = onToggleLike) {
                Icon(
                    imageVector = if (liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder,
                    contentDescription = "Like",
                    tint = if (liked) SpotifyGreen else Color.White,
                    modifier = Modifier.size(28.dp)
                )
            }
        }

        Spacer(Modifier.height(10.dp))

        // Seekbar
        val dur = state.durationMs.coerceAtLeast(1L)
        Slider(
            value = state.positionMs.coerceIn(0L, dur).toFloat(),
            onValueChange = { onSeek(it.toLong()) },
            valueRange = 0f..dur.toFloat(),
            colors = SliderDefaults.colors(
                thumbColor = Color.White,
                activeTrackColor = Color.White,
                inactiveTrackColor = Color.White.copy(alpha = 0.25f)
            ),
            modifier = Modifier.fillMaxWidth()
        )
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(formatTimeMs(state.positionMs), fontSize = 12.sp, color = SpotifySubdued)
            Text(formatTimeMs(dur), fontSize = 12.sp, color = SpotifySubdued)
        }

        Spacer(Modifier.height(10.dp))

        // Transport Controls
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            IconButton(onClick = onToggleShuffle) {
                Icon(
                    Icons.Rounded.Shuffle,
                    "Shuffle",
                    tint = if (state.shuffleEnabled) SpotifyGreen else Color.White
                )
            }
            IconButton(onClick = onPrev) {
                Icon(Icons.Rounded.SkipPrevious, "Previous", tint = Color.White, modifier = Modifier.size(38.dp))
            }
            Box(
                modifier = Modifier
                    .size(68.dp)
                    .clip(CircleShape)
                    .background(Color.White)
                    .clickable { onTogglePlay() },
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = if (state.isPlaying) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,
                    contentDescription = "Play/Pause",
                    tint = Color.Black,
                    modifier = Modifier.size(38.dp)
                )
            }
            IconButton(onClick = onNext) {
                Icon(Icons.Rounded.SkipNext, "Next", tint = Color.White, modifier = Modifier.size(38.dp))
            }
            IconButton(onClick = onCycleRepeat) {
                Icon(
                    imageVector = if (state.repeatMode == Player.REPEAT_MODE_ONE) Icons.Rounded.RepeatOne else Icons.Rounded.Repeat,
                    contentDescription = "Repeat",
                    tint = if (state.repeatMode != Player.REPEAT_MODE_OFF) SpotifyGreen else Color.White
                )
            }
        }

        Spacer(Modifier.height(14.dp))

        // Bottom Utility Bar: Lyrics, Sleep Timer, Up Next Queue
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            TextButton(onClick = { showLyricsSheet = true }) {
                Icon(
                    Icons.Rounded.Lyrics,
                    null,
                    tint = if (track.lyrics.isNotBlank()) Color.White else SpotifySubdued.copy(alpha = 0.5f),
                    modifier = Modifier.size(20.dp)
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    "Lyrics",
                    color = if (track.lyrics.isNotBlank()) Color.White else SpotifySubdued.copy(alpha = 0.5f),
                    fontSize = 12.sp,
                    fontWeight = FontWeight.SemiBold
                )
            }

            TextButton(onClick = { showSleepTimerSheet = true }) {
                Icon(
                    Icons.Rounded.Bedtime,
                    null,
                    tint = if (sleepActive) SpotifyGreen else Color.White,
                    modifier = Modifier.size(20.dp)
                )
                Spacer(Modifier.width(6.dp))
                val timerText = when {
                    state.sleepAtEndOfTrack -> "End"
                    state.sleepTimerRemainingSec > 0 -> formatTimeMs(state.sleepTimerRemainingSec * 1000L)
                    else -> "Sleep"
                }
                Text(
                    timerText,
                    color = if (sleepActive) SpotifyGreen else Color.White,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.SemiBold
                )
            }

            TextButton(onClick = { showQueueSheet = true }) {
                Icon(Icons.AutoMirrored.Rounded.QueueMusic, null, tint = Color.White, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(6.dp))
                Text(
                    "Queue (${state.queue.size})",
                    color = Color.White,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.SemiBold
                )
            }
        }
    }

    if (showQueueSheet) {
        QueueBottomSheet(
            api = api,
            state = state,
            onDismiss = { showQueueSheet = false },
            onJumpTo = {
                onJumpToQueue(it)
                showQueueSheet = false
            },
            onRemove = onRemoveFromQueue,
            onClearUpcoming = onClearUpcomingQueue
        )
    }

    if (showLyricsSheet) {
        LyricsBottomSheet(
            track = track,
            positionMs = state.positionMs,
            accentColor = bg,
            onSeek = onSeek,
            onDismiss = { showLyricsSheet = false }
        )
    }

    if (showSleepTimerSheet) {
        SleepTimerBottomSheet(
            state = state,
            onSelectMinutes = {
                onSetSleepTimerMinutes(it)
                showSleepTimerSheet = false
            },
            onSelectEndOfTrack = {
                onSetSleepAtEndOfTrack(true)
                showSleepTimerSheet = false
            },
            onDismiss = { showSleepTimerSheet = false }
        )
    }

    if (showAudioInfoDialog) {
        AlertDialog(
            onDismissRequest = { showAudioInfoDialog = false },
            containerColor = SpotifyElevated,
            title = { Text("Track Audio Details", color = Color.White, fontWeight = FontWeight.Bold) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text("Title: ${track.title}", color = Color.White, fontSize = 13.sp)
                    Text("Artist: ${track.artistName}", color = SpotifySubdued, fontSize = 13.sp)
                    if (track.albumTitle.isNotBlank()) Text("Album: ${track.albumTitle}", color = SpotifySubdued, fontSize = 13.sp)
                    Text("Format: ${track.format.uppercase()} (${track.codec.ifBlank { "unknown" }})", color = SpotifySubdued, fontSize = 13.sp)
                    if (track.bitrate > 0) Text("Source Bitrate: ${track.bitrate} kbps", color = SpotifySubdued, fontSize = 13.sp)
                    if (track.sampleRate > 0) Text("Sample Rate: ${track.sampleRate} Hz", color = SpotifySubdued, fontSize = 13.sp)
                    if (track.bitDepth > 0) Text("Bit Depth: ${track.bitDepth}-bit", color = SpotifySubdued, fontSize = 13.sp)
                }
            },
            confirmButton = {
                TextButton(onClick = { showAudioInfoDialog = false }) { Text("Close", color = SpotifyGreen) }
            }
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun QueueBottomSheet(
    api: SonoraApi,
    state: PlaybackUiState,
    onDismiss: () -> Unit,
    onJumpTo: (Int) -> Unit,
    onRemove: (Int) -> Unit,
    onClearUpcoming: () -> Unit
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
                .padding(horizontal = 16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text("Queue", color = Color.White, fontWeight = FontWeight.Black, fontSize = 20.sp)
                if (state.currentIndex in 0 until state.queue.lastIndex) {
                    TextButton(onClick = onClearUpcoming) {
                        Text("Clear Up Next", color = SpotifySubdued, fontSize = 12.sp)
                    }
                }
            }

            LazyColumn(
                modifier = Modifier.heightIn(max = 460.dp),
                contentPadding = PaddingValues(bottom = 20.dp)
            ) {
                itemsIndexed(state.queue) { idx, t ->
                    val isCurrent = idx == state.currentIndex
                    if (idx == state.currentIndex) {
                        Text(
                            "Now Playing",
                            color = SpotifySubdued,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold,
                            modifier = Modifier.padding(top = 8.dp, bottom = 4.dp)
                        )
                    } else if (idx == state.currentIndex + 1) {
                        Text(
                            "Next Up",
                            color = SpotifySubdued,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold,
                            modifier = Modifier.padding(top = 12.dp, bottom = 4.dp)
                        )
                    }

                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onJumpTo(idx) }
                            .padding(vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CoverArt(api.artworkUrl(t.artworkId), t.title, Modifier.size(44.dp))
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                t.title,
                                color = if (isCurrent) SpotifyGreen else Color.White,
                                fontWeight = if (isCurrent) FontWeight.Bold else FontWeight.Medium,
                                fontSize = 14.sp,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis
                            )
                            Text(t.artistName, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        if (!isCurrent) {
                            IconButton(onClick = { onRemove(idx) }, modifier = Modifier.size(34.dp)) {
                                Icon(Icons.Rounded.Close, "Remove", tint = SpotifySubdued, modifier = Modifier.size(18.dp))
                            }
                        }
                    }
                }
            }
        }
    }
}

private data class LyricLine(val timeMs: Long?, val text: String)

private val lrcLineRegex = Regex("""^\[(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?]\s*(.*)$""")

private fun parseLyrics(raw: String): List<LyricLine> {
    if (raw.isBlank()) return emptyList()
    return raw.lines().mapNotNull { line ->
        val trimmed = line.trim()
        if (trimmed.isEmpty()) return@mapNotNull null
        val match = lrcLineRegex.matchEntire(trimmed)
        if (match != null) {
            val mins = match.groupValues[1].toLongOrNull() ?: 0L
            val secs = match.groupValues[2].toLongOrNull() ?: 0L
            val fracStr = match.groupValues[3]
            val millis = when (fracStr.length) {
                1 -> (fracStr.toLongOrNull() ?: 0L) * 100L
                2 -> (fracStr.toLongOrNull() ?: 0L) * 10L
                3 -> fracStr.toLongOrNull() ?: 0L
                else -> 0L
            }
            val text = match.groupValues[4].trim()
            if (text.isEmpty()) null else LyricLine(mins * 60_000L + secs * 1000L + millis, text)
        } else {
            LyricLine(null, trimmed)
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun LyricsBottomSheet(
    track: TrackDto,
    positionMs: Long,
    accentColor: Color,
    onSeek: (Long) -> Unit,
    onDismiss: () -> Unit
) {
    val lines = remember(track.id, track.lyrics) { parseLyrics(track.lyrics) }
    val isSynced = remember(lines) { lines.any { it.timeMs != null } }
    val activeIdx = remember(lines, positionMs) {
        if (!isSynced) -1
        else lines.indexOfLast { (it.timeMs ?: Long.MAX_VALUE) <= positionMs }
    }
    val listState = rememberLazyListState()

    LaunchedEffect(activeIdx) {
        if (activeIdx >= 0) {
            runCatching { listState.animateScrollToItem((activeIdx - 2).coerceAtLeast(0)) }
        }
    }

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = accentColor.copy(alpha = 0.25f).compositeOver(SpotifyCard),
        dragHandle = { BottomSheetDefaults.DragHandle(color = Color.White.copy(alpha = 0.4f)) }
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .padding(horizontal = 20.dp)
        ) {
            Text(track.title, color = Color.White, fontWeight = FontWeight.Black, fontSize = 18.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(
                "${track.artistName}${if (isSynced) " • Synced Lyrics" else ""}",
                color = Color.White.copy(alpha = 0.7f),
                fontSize = 12.sp,
                modifier = Modifier.padding(bottom = 14.dp)
            )

            if (lines.isEmpty()) {
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(220.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        "No embedded or .lrc lyrics found for this track.",
                        color = SpotifySubdued,
                        fontSize = 14.sp
                    )
                }
            } else {
                LazyColumn(
                    state = listState,
                    modifier = Modifier.heightIn(max = 480.dp),
                    contentPadding = PaddingValues(bottom = 28.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    itemsIndexed(lines) { idx, line ->
                        val isActive = idx == activeIdx
                        Text(
                            text = line.text,
                            color = when {
                                !isSynced -> Color.White.copy(alpha = 0.92f)
                                isActive -> Color.White
                                idx < activeIdx -> Color.White.copy(alpha = 0.45f)
                                else -> Color.White.copy(alpha = 0.65f)
                            },
                            fontSize = if (isActive) 21.sp else 18.sp,
                            fontWeight = if (isActive || !isSynced) FontWeight.Bold else FontWeight.SemiBold,
                            lineHeight = 27.sp,
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable(enabled = line.timeMs != null) {
                                    line.timeMs?.let(onSeek)
                                }
                        )
                    }
                }
            }
        }
    }
}

private fun Color.compositeOver(background: Color): Color {
    val a = this.alpha
    val inv = 1f - a
    return Color(
        red = this.red * a + background.red * inv,
        green = this.green * a + background.green * inv,
        blue = this.blue * a + background.blue * inv,
        alpha = 1f
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SleepTimerBottomSheet(
    state: PlaybackUiState,
    onSelectMinutes: (Int) -> Unit,
    onSelectEndOfTrack: () -> Unit,
    onDismiss: () -> Unit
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
                .padding(horizontal = 20.dp, vertical = 8.dp)
        ) {
            Text("Sleep Timer", color = Color.White, fontWeight = FontWeight.Black, fontSize = 18.sp)
            Text("Automatically pause playback after:", color = SpotifySubdued, fontSize = 12.sp, modifier = Modifier.padding(top = 2.dp, bottom = 10.dp))

            val options = listOf(
                5 to "5 minutes",
                15 to "15 minutes",
                30 to "30 minutes",
                45 to "45 minutes",
                60 to "1 hour"
            )
            options.forEach { (mins, label) ->
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { onSelectMinutes(mins) }
                        .padding(vertical = 12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.Timer, null, tint = Color.White, modifier = Modifier.size(20.dp))
                    Spacer(Modifier.width(14.dp))
                    Text(label, color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.Medium)
                }
            }
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable { onSelectEndOfTrack() }
                    .padding(vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.SkipNext, null, tint = if (state.sleepAtEndOfTrack) SpotifyGreen else Color.White, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(14.dp))
                Text(
                    "End of current track",
                    color = if (state.sleepAtEndOfTrack) SpotifyGreen else Color.White,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.Medium
                )
            }
            if (state.sleepTimerRemainingSec > 0 || state.sleepAtEndOfTrack) {
                HorizontalDivider(color = Color.White.copy(alpha = 0.08f), modifier = Modifier.padding(vertical = 6.dp))
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { onSelectMinutes(0) }
                        .padding(vertical = 12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.TimerOff, null, tint = SpotifyDanger, modifier = Modifier.size(20.dp))
                    Spacer(Modifier.width(14.dp))
                    Text("Turn off timer", color = SpotifyDanger, fontSize = 15.sp, fontWeight = FontWeight.Bold)
                }
            }
            Spacer(Modifier.height(12.dp))
        }
    }
}
