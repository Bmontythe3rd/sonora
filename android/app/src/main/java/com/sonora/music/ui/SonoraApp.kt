package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.LibraryMusic
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import com.sonora.music.data.*
import com.sonora.music.playback.PlayerController
import kotlinx.coroutines.launch

private sealed interface AndroidRoute {
    data object Home : AndroidRoute
    data object Search : AndroidRoute
    data object Library : AndroidRoute
    data class Album(val id: String) : AndroidRoute
    data class Artist(val id: String) : AndroidRoute
    data class Playlist(val id: String) : AndroidRoute
    data object Likes : AndroidRoute
}

@Composable
fun SonoraApp(
    session: SessionStore,
    api: SonoraApi,
    player: PlayerController
) {
    var loggedIn by remember { mutableStateOf(session.isLoggedIn) }

    SonoraTheme {
        if (!loggedIn) {
            LoginScreen(session = session, api = api, onLoggedIn = { loggedIn = true })
        } else {
            MainShell(
                session = session,
                api = api,
                player = player,
                onLogout = {
                    session.clearAuth()
                    loggedIn = false
                }
            )
        }
    }
}

@Composable
private fun MainShell(
    session: SessionStore,
    api: SonoraApi,
    player: PlayerController,
    onLogout: () -> Unit
) {
    val playbackState by player.state.collectAsState()
    val scope = rememberCoroutineScope()

    var activeTab by remember { mutableStateOf(0) }
    var stack by remember { mutableStateOf<List<AndroidRoute>>(listOf(AndroidRoute.Home)) }
    var showNowPlaying by remember { mutableStateOf(false) }

    var homeData by remember { mutableStateOf<HomeResponse?>(null) }
    var likedTracks by remember { mutableStateOf<List<TrackDto>>(emptyList()) }
    var activePlaylist by remember { mutableStateOf<PlaylistDetailResponse?>(null) }

    val currentRoute = stack.last()

    fun push(route: AndroidRoute) {
        stack = stack + route
    }

    fun pop() {
        if (stack.size > 1) stack = stack.dropLast(1)
    }

    fun selectTab(index: Int) {
        activeTab = index
        stack = when (index) {
            0 -> listOf(AndroidRoute.Home)
            1 -> listOf(AndroidRoute.Search)
            else -> listOf(AndroidRoute.Library)
        }
    }

    fun toggleLike(track: TrackDto) {
        scope.launch {
            runCatching { api.toggleLike(track.id) }.onSuccess { liked ->
                player.updateTrackLiked(track.id, liked)
                runCatching { likedTracks = api.likes().tracks }
            }
        }
    }

    LaunchedEffect(Unit) {
        runCatching { homeData = api.home() }
        runCatching { likedTracks = api.likes().tracks }
    }

    LaunchedEffect(currentRoute) {
        when (currentRoute) {
            is AndroidRoute.Likes -> runCatching { likedTracks = api.likes().tracks }
            is AndroidRoute.Playlist -> runCatching { activePlaylist = api.playlist(currentRoute.id) }
            is AndroidRoute.Home -> runCatching { homeData = api.home() }
            else -> Unit
        }
    }

    if (showNowPlaying && playbackState.currentTrack != null) {
        NowPlayingScreen(
            api = api,
            state = playbackState,
            onDismiss = { showNowPlaying = false },
            onTogglePlay = { player.togglePlayPause() },
            onNext = { player.next() },
            onPrev = { player.previous() },
            onSeek = { player.seekTo(it) },
            onToggleShuffle = { player.toggleShuffle() },
            onCycleRepeat = { player.cycleRepeat() },
            onToggleLike = { playbackState.currentTrack?.let(::toggleLike) }
        )
        return
    }

    Scaffold(
        containerColor = SpotifySurface,
        bottomBar = {
            Column(Modifier.background(SpotifyBlack.copy(alpha = 0.96f)).navigationBarsPadding()) {
                MiniPlayerBar(
                    api = api,
                    state = playbackState,
                    onTogglePlay = { player.togglePlayPause() },
                    onOpenNowPlaying = { showNowPlaying = true }
                )
                NavigationBar(containerColor = Color.Transparent) {
                    NavigationBarItem(
                        selected = activeTab == 0,
                        onClick = { selectTab(0) },
                        icon = { Icon(Icons.Rounded.Home, "Home") },
                        label = { Text("Home") },
                        colors = NavigationBarItemDefaults.colors(
                            selectedIconColor = Color.White,
                            selectedTextColor = Color.White,
                            unselectedIconColor = SpotifySubdued,
                            unselectedTextColor = SpotifySubdued,
                            indicatorColor = Color.Transparent
                        )
                    )
                    NavigationBarItem(
                        selected = activeTab == 1,
                        onClick = { selectTab(1) },
                        icon = { Icon(Icons.Rounded.Search, "Search") },
                        label = { Text("Search") },
                        colors = NavigationBarItemDefaults.colors(
                            selectedIconColor = Color.White,
                            selectedTextColor = Color.White,
                            unselectedIconColor = SpotifySubdued,
                            unselectedTextColor = SpotifySubdued,
                            indicatorColor = Color.Transparent
                        )
                    )
                    NavigationBarItem(
                        selected = activeTab == 2,
                        onClick = { selectTab(2) },
                        icon = { Icon(Icons.Rounded.LibraryMusic, "Library") },
                        label = { Text("Library") },
                        colors = NavigationBarItemDefaults.colors(
                            selectedIconColor = Color.White,
                            selectedTextColor = Color.White,
                            unselectedIconColor = SpotifySubdued,
                            unselectedTextColor = SpotifySubdued,
                            indicatorColor = Color.Transparent
                        )
                    )
                }
            }
        }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(top = innerPadding.calculateTopPadding())
        ) {
            when (val r = currentRoute) {
                is AndroidRoute.Home -> HomeScreen(
                    api = api,
                    home = homeData,
                    onOpenAlbum = { push(AndroidRoute.Album(it)) },
                    onOpenArtist = { push(AndroidRoute.Artist(it)) },
                    onOpenLikes = { push(AndroidRoute.Likes) },
                    onPlayTracks = { list, idx -> player.playTracks(list, idx) }
                )
                is AndroidRoute.Search -> SearchScreen(
                    api = api,
                    onOpenAlbum = { push(AndroidRoute.Album(it)) },
                    onOpenArtist = { push(AndroidRoute.Artist(it)) },
                    onPlayTracks = { list, idx -> player.playTracks(list, idx) }
                )
                is AndroidRoute.Library -> LibraryScreen(
                    session = session,
                    api = api,
                    onOpenAlbum = { push(AndroidRoute.Album(it)) },
                    onOpenArtist = { push(AndroidRoute.Artist(it)) },
                    onOpenPlaylist = { push(AndroidRoute.Playlist(it)) },
                    onOpenLikes = { push(AndroidRoute.Likes) },
                    onLogout = onLogout
                )
                is AndroidRoute.Album -> AlbumDetailScreen(
                    api = api,
                    albumId = r.id,
                    currentTrackId = playbackState.currentTrack?.id,
                    onBack = { pop() },
                    onOpenArtist = { push(AndroidRoute.Artist(it)) },
                    onPlayTracks = { list, idx -> player.playTracks(list, idx) },
                    onToggleLike = ::toggleLike
                )
                is AndroidRoute.Artist -> ArtistDetailScreen(
                    api = api,
                    artistId = r.id,
                    currentTrackId = playbackState.currentTrack?.id,
                    onBack = { pop() },
                    onOpenAlbum = { push(AndroidRoute.Album(it)) },
                    onPlayTracks = { list, idx -> player.playTracks(list, idx) },
                    onToggleLike = ::toggleLike
                )
                is AndroidRoute.Likes -> TrackCollectionScreen(
                    api = api,
                    title = "Liked Songs",
                    subtitle = "${likedTracks.size} songs",
                    headerColor = Color(0xFF5038A0),
                    tracks = likedTracks,
                    currentTrackId = playbackState.currentTrack?.id,
                    onBack = { pop() },
                    onPlayTracks = { list, idx -> player.playTracks(list, idx) },
                    onToggleLike = ::toggleLike
                )
                is AndroidRoute.Playlist -> {
                    val pl = activePlaylist
                    if (pl != null) {
                        TrackCollectionScreen(
                            api = api,
                            title = pl.playlist.name,
                            subtitle = "${pl.tracks.size} songs",
                            headerColor = Color(0xFF1E3A5F),
                            tracks = pl.tracks,
                            currentTrackId = playbackState.currentTrack?.id,
                            onBack = { pop() },
                            onPlayTracks = { list, idx -> player.playTracks(list, idx) },
                            onToggleLike = ::toggleLike
                        )
                    } else {
                        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            CircularProgressIndicator(color = SpotifyGreen)
                        }
                    }
                }
            }
        }
    }
}
