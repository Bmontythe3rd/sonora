package com.sonora.music.ui

import androidx.activity.compose.BackHandler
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
import androidx.compose.ui.text.font.FontWeight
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
    data class Genre(val name: String) : AndroidRoute
    data object Likes : AndroidRoute
    data object Settings : AndroidRoute
    data object Admin : AndroidRoute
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
    val snackbarHostState = remember { SnackbarHostState() }

    var currentUser by remember { mutableStateOf<UserDto?>(null) }
    var activeTab by remember { mutableStateOf(0) }
    var stack by remember { mutableStateOf<List<AndroidRoute>>(listOf(AndroidRoute.Home)) }
    var showNowPlaying by remember { mutableStateOf(false) }

    var homeData by remember { mutableStateOf<HomeResponse?>(null) }
    var playlists by remember { mutableStateOf<List<PlaylistDto>>(emptyList()) }
    var likedTracks by remember { mutableStateOf<List<TrackDto>>(emptyList()) }
    var activePlaylist by remember { mutableStateOf<PlaylistDetailResponse?>(null) }

    // Shared modal / bottom sheet states
    var trackMenuTarget by remember { mutableStateOf<TrackDto?>(null) }
    var trackMenuPlaylistId by remember { mutableStateOf<String?>(null) }
    var addToPlaylistTrack by remember { mutableStateOf<TrackDto?>(null) }
    var showCreatePlaylistDialog by remember { mutableStateOf(false) }
    var pendingTrackForNewPlaylist by remember { mutableStateOf<TrackDto?>(null) }
    var editingPlaylist by remember { mutableStateOf<PlaylistDto?>(null) }
    var confirmDeletePlaylist by remember { mutableStateOf<PlaylistDto?>(null) }

    val currentRoute = stack.last()
    val likedTrackIds = remember(likedTracks) { likedTracks.map { it.id }.toSet() }
    val isAdmin = currentUser?.isAdmin ?: session.isAdmin
    val canManagePlaylists = currentUser?.canManagePlaylists ?: true
    val userInitial = (currentUser?.displayName?.ifBlank { currentUser?.username } ?: session.username).ifBlank { "S" }

    fun showMessage(msg: String) {
        scope.launch {
            snackbarHostState.currentSnackbarData?.dismiss()
            snackbarHostState.showSnackbar(msg, duration = SnackbarDuration.Short)
        }
    }

    fun push(route: AndroidRoute) {
        if (stack.lastOrNull() != route) {
            stack = stack + route
        }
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

    suspend fun refreshCoreData() {
        runCatching { homeData = api.home() }
        runCatching { playlists = api.playlists().playlists }
        runCatching { likedTracks = api.likes().tracks }
    }

    fun toggleLike(track: TrackDto) {
        scope.launch {
            runCatching { api.toggleLike(track.id) }
                .onSuccess { liked ->
                    player.updateTrackLiked(track.id, liked)
                    runCatching { likedTracks = api.likes().tracks }
                    showMessage(if (liked) "Added to Liked Songs" else "Removed from Liked Songs")
                }
                .onFailure { showMessage(it.message ?: "Could not update like") }
        }
    }

    fun openTrackMenu(track: TrackDto, inPlaylistId: String? = null) {
        trackMenuTarget = track
        trackMenuPlaylistId = inPlaylistId
    }

    // Native Android Back gesture / button handling
    BackHandler(enabled = showNowPlaying || stack.size > 1) {
        if (showNowPlaying) {
            showNowPlaying = false
        } else if (stack.size > 1) {
            pop()
        }
    }

    LaunchedEffect(Unit) {
        runCatching { currentUser = api.me() }
        refreshCoreData()
    }

    LaunchedEffect(currentRoute) {
        when (currentRoute) {
            is AndroidRoute.Likes -> runCatching { likedTracks = api.likes().tracks }
            is AndroidRoute.Playlist -> {
                activePlaylist = null
                runCatching { activePlaylist = api.playlist(currentRoute.id) }
            }
            is AndroidRoute.Home -> runCatching { homeData = api.home() }
            is AndroidRoute.Library -> runCatching { playlists = api.playlists().playlists }
            else -> Unit
        }
    }

    val currentTrack = playbackState.currentTrack
    val currentTrackLiked = currentTrack != null && (currentTrack.id in likedTrackIds || currentTrack.liked)

    Box(Modifier.fillMaxSize()) {
        if (showNowPlaying && currentTrack != null) {
            NowPlayingScreen(
                api = api,
                state = playbackState,
                liked = currentTrackLiked,
                canManagePlaylists = canManagePlaylists,
                onDismiss = { showNowPlaying = false },
                onTogglePlay = { player.togglePlayPause() },
                onNext = { player.next() },
                onPrev = { player.previous() },
                onSeek = { player.seekTo(it) },
                onToggleShuffle = { player.toggleShuffle() },
                onCycleRepeat = { player.cycleRepeat() },
                onToggleLike = { toggleLike(currentTrack) },
                onAddToPlaylist = { addToPlaylistTrack = it },
                onOpenTrackMenu = { openTrackMenu(it) },
                onOpenAlbum = { id -> push(AndroidRoute.Album(id)) },
                onOpenArtist = { id -> push(AndroidRoute.Artist(id)) },
                onJumpToQueue = { player.jumpToQueueIndex(it) },
                onRemoveFromQueue = {
                    player.removeFromQueue(it)
                    showMessage("Removed from queue")
                },
                onClearUpcomingQueue = {
                    player.clearUpcomingQueue()
                    showMessage("Cleared upcoming queue")
                },
                onSetSleepTimerMinutes = { mins ->
                    player.setSleepTimerMinutes(mins)
                    showMessage(if (mins > 0) "Sleep timer set for $mins min" else "Sleep timer turned off")
                },
                onSetSleepAtEndOfTrack = { enabled ->
                    player.setSleepAtEndOfTrack(enabled)
                    showMessage(if (enabled) "Will pause at end of track" else "Sleep timer turned off")
                }
            )
        } else {
            Scaffold(
                containerColor = SpotifySurface,
                snackbarHost = { SnackbarHost(snackbarHostState) },
                bottomBar = {
                    Column(Modifier.background(SpotifyBlack.copy(alpha = 0.96f)).navigationBarsPadding()) {
                        MiniPlayerBar(
                            api = api,
                            state = playbackState,
                            liked = currentTrackLiked,
                            onTogglePlay = { player.togglePlayPause() },
                            onToggleLike = { currentTrack?.let(::toggleLike) },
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
                            playlists = playlists,
                            isAdmin = isAdmin,
                            userInitial = userInitial,
                            onOpenAlbum = { push(AndroidRoute.Album(it)) },
                            onOpenArtist = { push(AndroidRoute.Artist(it)) },
                            onOpenPlaylist = { push(AndroidRoute.Playlist(it)) },
                            onOpenLikes = { push(AndroidRoute.Likes) },
                            onOpenSettings = { push(AndroidRoute.Settings) },
                            onOpenAdmin = { push(AndroidRoute.Admin) },
                            onRefresh = {
                                scope.launch {
                                    refreshCoreData()
                                    showMessage("Library refreshed")
                                }
                            },
                            onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) }
                        )
                        is AndroidRoute.Search -> SearchScreen(
                            api = api,
                            currentTrackId = currentTrack?.id,
                            likedTrackIds = likedTrackIds,
                            onOpenAlbum = { push(AndroidRoute.Album(it)) },
                            onOpenArtist = { push(AndroidRoute.Artist(it)) },
                            onOpenPlaylist = { push(AndroidRoute.Playlist(it)) },
                            onOpenGenre = { push(AndroidRoute.Genre(it)) },
                            onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) },
                            onToggleLike = ::toggleLike,
                            onOpenTrackMenu = { openTrackMenu(it) }
                        )
                        is AndroidRoute.Library -> LibraryScreen(
                            api = api,
                            playlists = playlists,
                            likedCount = likedTracks.size,
                            isAdmin = isAdmin,
                            canManagePlaylists = canManagePlaylists,
                            onCreatePlaylist = {
                                pendingTrackForNewPlaylist = null
                                showCreatePlaylistDialog = true
                            },
                            onOpenAlbum = { push(AndroidRoute.Album(it)) },
                            onOpenArtist = { push(AndroidRoute.Artist(it)) },
                            onOpenPlaylist = { push(AndroidRoute.Playlist(it)) },
                            onOpenLikes = { push(AndroidRoute.Likes) },
                            onOpenSettings = { push(AndroidRoute.Settings) },
                            onOpenAdmin = { push(AndroidRoute.Admin) }
                        )
                        is AndroidRoute.Album -> AlbumDetailScreen(
                            api = api,
                            albumId = r.id,
                            currentTrackId = currentTrack?.id,
                            likedTrackIds = likedTrackIds,
                            onBack = { pop() },
                            onOpenArtist = { push(AndroidRoute.Artist(it)) },
                            onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) },
                            onToggleLike = ::toggleLike,
                            onOpenTrackMenu = { openTrackMenu(it) }
                        )
                        is AndroidRoute.Artist -> ArtistDetailScreen(
                            api = api,
                            artistId = r.id,
                            currentTrackId = currentTrack?.id,
                            likedTrackIds = likedTrackIds,
                            onBack = { pop() },
                            onOpenAlbum = { push(AndroidRoute.Album(it)) },
                            onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) },
                            onToggleLike = ::toggleLike,
                            onOpenTrackMenu = { openTrackMenu(it) }
                        )
                        is AndroidRoute.Genre -> GenreDetailScreen(
                            api = api,
                            genre = r.name,
                            onBack = { pop() },
                            onOpenAlbum = { push(AndroidRoute.Album(it)) }
                        )
                        is AndroidRoute.Likes -> TrackCollectionScreen(
                            api = api,
                            title = "Liked Songs",
                            subtitle = "${likedTracks.size} songs",
                            headerColor = Color(0xFF5038A0),
                            tracks = likedTracks,
                            currentTrackId = currentTrack?.id,
                            likedTrackIds = likedTrackIds,
                            onBack = { pop() },
                            onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) },
                            onToggleLike = ::toggleLike,
                            onOpenTrackMenu = { openTrackMenu(it) }
                        )
                        is AndroidRoute.Playlist -> {
                            val pl = activePlaylist
                            if (pl != null) {
                                PlaylistDetailScreen(
                                    api = api,
                                    detail = pl,
                                    currentTrackId = currentTrack?.id,
                                    likedTrackIds = likedTrackIds,
                                    canManagePlaylists = canManagePlaylists,
                                    onBack = { pop() },
                                    onPlayTracks = { list, idx, shuf -> player.playTracks(list, idx, shuf) },
                                    onToggleLike = ::toggleLike,
                                    onEditPlaylist = { editingPlaylist = pl.playlist },
                                    onDeletePlaylist = { confirmDeletePlaylist = pl.playlist },
                                    onOpenTrackMenu = { t -> openTrackMenu(t, inPlaylistId = pl.playlist.id) }
                                )
                            } else {
                                Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                                    CircularProgressIndicator(color = SpotifyGreen)
                                }
                            }
                        }
                        is AndroidRoute.Settings -> SettingsScreen(
                            session = session,
                            api = api,
                            currentUser = currentUser,
                            onBack = { pop() },
                            onOpenAdmin = { push(AndroidRoute.Admin) },
                            onLogout = onLogout,
                            onMessage = ::showMessage
                        )
                        is AndroidRoute.Admin -> AdminScreen(
                            api = api,
                            currentUser = currentUser,
                            onBack = { pop() },
                            onLibraryChanged = {
                                scope.launch { refreshCoreData() }
                            },
                            onMessage = ::showMessage
                        )
                    }
                }
            }
        }

        // Snackbar overlay visible even over Now Playing
        if (showNowPlaying) {
            SnackbarHost(
                hostState = snackbarHostState,
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .navigationBarsPadding()
            )
        }
    }

    // Track Options Bottom Sheet (available from any screen & Now Playing)
    trackMenuTarget?.let { targetTrack ->
        val plId = trackMenuPlaylistId
        val isLiked = targetTrack.id in likedTrackIds || targetTrack.liked
        TrackActionSheet(
            api = api,
            track = targetTrack.copy(liked = isLiked),
            canManagePlaylists = canManagePlaylists,
            onDismiss = {
                trackMenuTarget = null
                trackMenuPlaylistId = null
            },
            onToggleLike = { toggleLike(targetTrack) },
            onAddToPlaylist = { addToPlaylistTrack = targetTrack },
            onPlayNext = {
                player.playNext(targetTrack)
                showMessage("Playing \"${targetTrack.title}\" next")
            },
            onAddToQueue = {
                player.addToQueue(targetTrack)
                showMessage("Added \"${targetTrack.title}\" to queue")
            },
            onGoToAlbum = if (targetTrack.albumId.isNotBlank()) {
                {
                    showNowPlaying = false
                    push(AndroidRoute.Album(targetTrack.albumId))
                }
            } else null,
            onGoToArtist = if (targetTrack.artistId.isNotBlank()) {
                {
                    showNowPlaying = false
                    push(AndroidRoute.Artist(targetTrack.artistId))
                }
            } else null,
            onRemoveFromPlaylist = if (plId != null && canManagePlaylists) {
                {
                    scope.launch {
                        runCatching { api.removeTrackFromPlaylist(plId, targetTrack.id) }
                            .onSuccess {
                                runCatching { activePlaylist = api.playlist(plId) }
                                runCatching { playlists = api.playlists().playlists }
                                showMessage("Removed from playlist")
                            }
                            .onFailure { showMessage(it.message ?: "Failed to remove track") }
                    }
                }
            } else null
        )
    }

    // Add to Playlist Picker Sheet
    addToPlaylistTrack?.let { track ->
        AddToPlaylistSheet(
            api = api,
            track = track,
            playlists = playlists,
            onDismiss = { addToPlaylistTrack = null },
            onCreateNewPlaylist = {
                pendingTrackForNewPlaylist = track
                addToPlaylistTrack = null
                showCreatePlaylistDialog = true
            },
            onSelectPlaylist = { pl ->
                addToPlaylistTrack = null
                scope.launch {
                    runCatching { api.addTrackToPlaylist(pl.id, track.id) }
                        .onSuccess {
                            runCatching { playlists = api.playlists().playlists }
                            if (currentRoute is AndroidRoute.Playlist && currentRoute.id == pl.id) {
                                runCatching { activePlaylist = api.playlist(pl.id) }
                            }
                            showMessage("Added to \"${pl.name}\"")
                        }
                        .onFailure { showMessage(it.message ?: "Could not add to playlist") }
                }
            }
        )
    }

    // Create Playlist Dialog
    if (showCreatePlaylistDialog) {
        PlaylistEditorDialog(
            title = "Create Playlist",
            confirmLabel = "Create",
            onDismiss = {
                showCreatePlaylistDialog = false
                pendingTrackForNewPlaylist = null
            },
            onConfirm = { name, desc, onError ->
                scope.launch {
                    runCatching { api.createPlaylist(name, desc) }
                        .onSuccess { created ->
                            val trackToAdd = pendingTrackForNewPlaylist
                            if (trackToAdd != null) {
                                runCatching { api.addTrackToPlaylist(created.id, trackToAdd.id) }
                            }
                            showCreatePlaylistDialog = false
                            pendingTrackForNewPlaylist = null
                            runCatching { playlists = api.playlists().playlists }
                            if (trackToAdd != null) {
                                showMessage("Created \"${created.name}\" & added track")
                            } else {
                                showMessage("Created \"${created.name}\"")
                                push(AndroidRoute.Playlist(created.id))
                            }
                        }
                        .onFailure { onError(it.message ?: "Failed to create playlist") }
                }
            }
        )
    }

    // Edit Playlist Dialog
    editingPlaylist?.let { pl ->
        PlaylistEditorDialog(
            initialName = pl.name,
            initialDescription = pl.description,
            title = "Edit Playlist",
            confirmLabel = "Save",
            onDismiss = { editingPlaylist = null },
            onConfirm = { name, desc, onError ->
                scope.launch {
                    runCatching { api.updatePlaylist(pl.id, name, desc) }
                        .onSuccess {
                            editingPlaylist = null
                            runCatching { playlists = api.playlists().playlists }
                            if (currentRoute is AndroidRoute.Playlist && currentRoute.id == pl.id) {
                                runCatching { activePlaylist = api.playlist(pl.id) }
                            }
                            showMessage("Updated \"$name\"")
                        }
                        .onFailure { onError(it.message ?: "Failed to update playlist") }
                }
            }
        )
    }

    // Delete Playlist Confirmation Dialog
    confirmDeletePlaylist?.let { pl ->
        AlertDialog(
            onDismissRequest = { confirmDeletePlaylist = null },
            containerColor = SpotifyElevated,
            title = { Text("Delete Playlist?", color = Color.White, fontWeight = FontWeight.Bold) },
            text = { Text("Delete \"${pl.name}\"? Your music files will not be deleted.", color = SpotifySubdued) },
            confirmButton = {
                TextButton(onClick = {
                    confirmDeletePlaylist = null
                    scope.launch {
                        runCatching { api.deletePlaylist(pl.id) }
                            .onSuccess {
                                runCatching { playlists = api.playlists().playlists }
                                if (currentRoute is AndroidRoute.Playlist && currentRoute.id == pl.id) {
                                    pop()
                                }
                                showMessage("Deleted \"${pl.name}\"")
                            }
                            .onFailure { showMessage(it.message ?: "Failed to delete playlist") }
                    }
                }) { Text("Delete", color = SpotifyDanger, fontWeight = FontWeight.Bold) }
            },
            dismissButton = {
                TextButton(onClick = { confirmDeletePlaylist = null }) { Text("Cancel", color = SpotifySubdued) }
            }
        )
    }
}
