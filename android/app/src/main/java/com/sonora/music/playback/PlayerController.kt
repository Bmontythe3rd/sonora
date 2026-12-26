package com.sonora.music.playback

import android.content.ComponentName
import android.content.Context
import android.net.Uri
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.Player
import androidx.media3.session.MediaController
import androidx.media3.session.SessionToken
import com.google.common.util.concurrent.ListenableFuture
import com.google.common.util.concurrent.MoreExecutors
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.TrackDto
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class PlaybackUiState(
    val currentTrack: TrackDto? = null,
    val queue: List<TrackDto> = emptyList(),
    val currentIndex: Int = -1,
    val isPlaying: Boolean = false,
    val positionMs: Long = 0L,
    val durationMs: Long = 0L,
    val shuffleEnabled: Boolean = false,
    val repeatMode: Int = Player.REPEAT_MODE_OFF
)

class PlayerController(
    context: Context,
    private val api: SonoraApi
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
    private var controllerFuture: ListenableFuture<MediaController>? = null
    private var controller: MediaController? = null

    private val _state = MutableStateFlow(PlaybackUiState())
    val state: StateFlow<PlaybackUiState> = _state.asStateFlow()

    private var trackQueue: List<TrackDto> = emptyList()

    init {
        val token = SessionToken(context, ComponentName(context, PlaybackService::class.java))
        val future = MediaController.Builder(context, token).buildAsync()
        controllerFuture = future
        future.addListener({
            val mc = runCatching { future.get() }.getOrNull() ?: return@addListener
            controller = mc
            mc.addListener(object : Player.Listener {
                override fun onIsPlayingChanged(isPlaying: Boolean) {
                    syncState()
                }

                override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
                    syncState()
                    val cur = _state.value.currentTrack
                    if (cur != null) {
                        scope.launch { api.recordPlay(cur.id) }
                    }
                }

                override fun onPlaybackStateChanged(playbackState: Int) {
                    syncState()
                }

                override fun onShuffleModeEnabledChanged(shuffleModeEnabled: Boolean) {
                    syncState()
                }

                override fun onRepeatModeChanged(repeatMode: Int) {
                    syncState()
                }
            })
            syncState()
        }, MoreExecutors.directExecutor())

        // Periodic position ticker for smooth scrubber
        scope.launch {
            while (true) {
                val mc = controller
                if (mc != null && mc.isPlaying) {
                    val dur = mc.duration.takeIf { it > 0 }
                        ?: ((_state.value.currentTrack?.duration ?: 0.0) * 1000).toLong()
                    _state.value = _state.value.copy(
                        positionMs = mc.currentPosition.coerceAtLeast(0L),
                        durationMs = dur
                    )
                }
                delay(500)
            }
        }
    }

    fun playTracks(tracks: List<TrackDto>, startIndex: Int = 0) {
        val mc = controller ?: return
        if (tracks.isEmpty()) return
        val idx = startIndex.coerceIn(0, tracks.lastIndex)
        trackQueue = tracks

        val items = tracks.map { t ->
            val meta = MediaMetadata.Builder()
                .setTitle(t.title)
                .setArtist(t.artistName)
                .setAlbumTitle(t.albumTitle)
                .apply {
                    api.artworkUrl(t.artworkId)?.let { setArtworkUri(Uri.parse(it)) }
                }
                .build()
            MediaItem.Builder()
                .setMediaId(t.id)
                .setUri(api.streamUrl(t.id))
                .setMediaMetadata(meta)
                .build()
        }

        mc.setMediaItems(items, idx, 0L)
        mc.prepare()
        mc.play()
        syncState()
        scope.launch { api.recordPlay(tracks[idx].id) }
    }

    fun togglePlayPause() {
        val mc = controller ?: return
        if (mc.isPlaying) mc.pause() else mc.play()
    }

    fun next() {
        controller?.seekToNextMediaItem()
    }

    fun previous() {
        val mc = controller ?: return
        if (mc.currentPosition > 3000L) mc.seekTo(0L) else mc.seekToPreviousMediaItem()
    }

    fun seekTo(ms: Long) {
        controller?.seekTo(ms)
        _state.value = _state.value.copy(positionMs = ms)
    }

    fun toggleShuffle() {
        val mc = controller ?: return
        mc.shuffleModeEnabled = !mc.shuffleModeEnabled
    }

    fun cycleRepeat() {
        val mc = controller ?: return
        mc.repeatMode = when (mc.repeatMode) {
            Player.REPEAT_MODE_OFF -> Player.REPEAT_MODE_ALL
            Player.REPEAT_MODE_ALL -> Player.REPEAT_MODE_ONE
            else -> Player.REPEAT_MODE_OFF
        }
    }

    fun updateTrackLiked(trackId: String, liked: Boolean) {
        trackQueue = trackQueue.map { if (it.id == trackId) it.copy(liked = liked) else it }
        syncState()
    }

    private fun syncState() {
        val mc = controller ?: return
        val idx = mc.currentMediaItemIndex
        val current = trackQueue.getOrNull(idx)
        val dur = mc.duration.takeIf { it > 0 } ?: ((current?.duration ?: 0.0) * 1000).toLong()
        _state.value = PlaybackUiState(
            currentTrack = current,
            queue = trackQueue,
            currentIndex = idx,
            isPlaying = mc.isPlaying,
            positionMs = mc.currentPosition.coerceAtLeast(0L),
            durationMs = dur,
            shuffleEnabled = mc.shuffleModeEnabled,
            repeatMode = mc.repeatMode
        )
    }

    fun release() {
        controllerFuture?.let { MediaController.releaseFuture(it) }
    }
}
