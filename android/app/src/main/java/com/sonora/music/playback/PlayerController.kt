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
import kotlinx.coroutines.Job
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
    val repeatMode: Int = Player.REPEAT_MODE_OFF,
    val sleepTimerRemainingSec: Int = 0,
    val sleepAtEndOfTrack: Boolean = false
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
    private var sleepTimerJob: Job? = null
    private var sleepRemainingSec: Int = 0
    private var sleepAtEndOfTrack: Boolean = false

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
                    if (sleepAtEndOfTrack && reason == Player.MEDIA_ITEM_TRANSITION_REASON_AUTO) {
                        sleepAtEndOfTrack = false
                        mc.pause()
                    }
                    syncState()
                    val cur = _state.value.currentTrack
                    if (cur != null) {
                        scope.launch { api.recordPlay(cur.id) }
                    }
                }

                override fun onPlaybackStateChanged(playbackState: Int) {
                    if (sleepAtEndOfTrack && playbackState == Player.STATE_ENDED) {
                        sleepAtEndOfTrack = false
                    }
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

        // Periodic position ticker for smooth scrubber & lyrics sync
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
                delay(400)
            }
        }
    }

    private fun buildMediaItem(t: TrackDto): MediaItem {
        val meta = MediaMetadata.Builder()
            .setTitle(t.title)
            .setArtist(t.artistName)
            .setAlbumTitle(t.albumTitle)
            .apply {
                api.artworkUrl(t.artworkId)?.let { setArtworkUri(Uri.parse(it)) }
            }
            .build()
        return MediaItem.Builder()
            .setMediaId(t.id)
            .setUri(api.streamUrl(t.id))
            .setMediaMetadata(meta)
            .build()
    }

    fun playTracks(tracks: List<TrackDto>, startIndex: Int = 0, shuffle: Boolean = false) {
        val mc = controller ?: return
        if (tracks.isEmpty()) return
        val idx = startIndex.coerceIn(0, tracks.lastIndex)
        trackQueue = tracks.toList()

        val items = trackQueue.map(::buildMediaItem)
        mc.shuffleModeEnabled = shuffle
        mc.setMediaItems(items, idx, 0L)
        mc.prepare()
        mc.play()
        syncState()
        scope.launch { api.recordPlay(trackQueue[idx].id) }
    }

    fun playNext(track: TrackDto) {
        val mc = controller ?: return
        if (trackQueue.isEmpty() || mc.mediaItemCount == 0) {
            playTracks(listOf(track), 0)
            return
        }
        val insertIdx = (mc.currentMediaItemIndex + 1).coerceIn(0, trackQueue.size)
        val mutable = trackQueue.toMutableList()
        mutable.add(insertIdx, track)
        trackQueue = mutable
        mc.addMediaItem(insertIdx, buildMediaItem(track))
        syncState()
    }

    fun addToQueue(track: TrackDto) {
        val mc = controller ?: return
        if (trackQueue.isEmpty() || mc.mediaItemCount == 0) {
            playTracks(listOf(track), 0)
            return
        }
        trackQueue = trackQueue + track
        mc.addMediaItem(buildMediaItem(track))
        syncState()
    }

    fun jumpToQueueIndex(index: Int) {
        val mc = controller ?: return
        if (index !in trackQueue.indices) return
        mc.seekTo(index, 0L)
        if (!mc.isPlaying) mc.play()
        syncState()
    }

    fun removeFromQueue(index: Int) {
        val mc = controller ?: return
        if (index !in trackQueue.indices) return
        if (index == mc.currentMediaItemIndex) return
        val mutable = trackQueue.toMutableList()
        mutable.removeAt(index)
        trackQueue = mutable
        mc.removeMediaItem(index)
        syncState()
    }

    fun clearUpcomingQueue() {
        val mc = controller ?: return
        val curIdx = mc.currentMediaItemIndex
        if (curIdx < 0 || curIdx >= trackQueue.lastIndex) return
        mc.removeMediaItems(curIdx + 1, mc.mediaItemCount)
        trackQueue = trackQueue.take(curIdx + 1)
        syncState()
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

    fun setSleepTimerMinutes(minutes: Int) {
        sleepTimerJob?.cancel()
        sleepAtEndOfTrack = false
        if (minutes <= 0) {
            sleepRemainingSec = 0
            syncState()
            return
        }
        sleepRemainingSec = minutes * 60
        syncState()
        sleepTimerJob = scope.launch {
            while (sleepRemainingSec > 0) {
                delay(1000)
                sleepRemainingSec = (sleepRemainingSec - 1).coerceAtLeast(0)
                _state.value = _state.value.copy(sleepTimerRemainingSec = sleepRemainingSec)
                if (sleepRemainingSec == 0) {
                    controller?.pause()
                }
            }
        }
    }

    fun setSleepAtEndOfTrack(enabled: Boolean) {
        sleepTimerJob?.cancel()
        sleepRemainingSec = 0
        sleepAtEndOfTrack = enabled
        syncState()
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
            repeatMode = mc.repeatMode,
            sleepTimerRemainingSec = sleepRemainingSec,
            sleepAtEndOfTrack = sleepAtEndOfTrack
        )
    }

    fun release() {
        sleepTimerJob?.cancel()
        controllerFuture?.let { MediaController.releaseFuture(it) }
    }
}
