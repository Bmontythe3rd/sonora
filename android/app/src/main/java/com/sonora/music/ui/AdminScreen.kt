package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.sonora.music.data.*
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

@Composable
fun AdminScreen(
    api: SonoraApi,
    currentUser: UserDto?,
    onBack: () -> Unit,
    onLibraryChanged: () -> Unit,
    onMessage: (String) -> Unit
) {
    val scope = rememberCoroutineScope()
    var activeTab by remember { mutableStateOf(0) } // 0=Library, 1=NAS Sources, 2=Users

    // Library / Scanner state
    var statsResp by remember { mutableStateOf<StatsResponse?>(null) }
    var scanStatus by remember { mutableStateOf<ScanStatusDto?>(null) }

    // Music Sources state
    var sources by remember { mutableStateOf<List<MusicSourceDto>>(emptyList()) }
    var defaultDir by remember { mutableStateOf("") }
    var editingSource by remember { mutableStateOf<MusicSourceDto?>(null) }
    var showSourceDialog by remember { mutableStateOf(false) }
    var confirmDeleteSource by remember { mutableStateOf<MusicSourceDto?>(null) }

    // Users state
    var users by remember { mutableStateOf<List<UserDto>>(emptyList()) }
    var editingUser by remember { mutableStateOf<UserDto?>(null) }
    var showUserDialog by remember { mutableStateOf(false) }
    var confirmDeleteUser by remember { mutableStateOf<UserDto?>(null) }
    var confirmReset2FAUser by remember { mutableStateOf<UserDto?>(null) }

    var loading by remember { mutableStateOf(true) }
    var errorBanner by remember { mutableStateOf<String?>(null) }

    suspend fun refreshStats() {
        runCatching { api.stats() }.onSuccess {
            statsResp = it
            scanStatus = it.scanStatus
        }.onFailure { errorBanner = it.message }
    }

    suspend fun refreshSources() {
        runCatching { api.adminSources() }.onSuccess {
            sources = it.sources
            defaultDir = it.defaultDir
        }.onFailure { errorBanner = it.message }
    }

    suspend fun refreshUsers() {
        runCatching { api.adminUsers() }.onSuccess {
            users = it.users
        }.onFailure { errorBanner = it.message }
    }

    LaunchedEffect(Unit) {
        loading = true
        refreshStats()
        refreshSources()
        refreshUsers()
        loading = false
    }

    // Live scan progress polling while scanning
    LaunchedEffect(scanStatus?.scanning) {
        while (scanStatus?.scanning == true) {
            delay(1500)
            val st = runCatching { api.scanStatus() }.getOrNull() ?: break
            scanStatus = st
            if (!st.scanning) {
                refreshStats()
                refreshSources()
                onLibraryChanged()
                onMessage("Library scan complete")
            }
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface)
    ) {
        // Header
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 8.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                Column {
                    Text("ADMIN CONSOLE", color = SpotifyGreen, fontSize = 10.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.sp)
                    Text("Server Management", color = Color.White, fontSize = 20.sp, fontWeight = FontWeight.Black)
                }
            }
            if (activeTab == 1) {
                FilledTonalButton(
                    onClick = {
                        editingSource = null
                        showSourceDialog = true
                    },
                    colors = ButtonDefaults.filledTonalButtonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                    shape = CircleShape,
                    contentPadding = PaddingValues(horizontal = 14.dp, vertical = 6.dp)
                ) {
                    Icon(Icons.Rounded.Add, null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("Add NAS", fontWeight = FontWeight.Bold, fontSize = 13.sp)
                }
            } else if (activeTab == 2) {
                FilledTonalButton(
                    onClick = {
                        editingUser = null
                        showUserDialog = true
                    },
                    colors = ButtonDefaults.filledTonalButtonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                    shape = CircleShape,
                    contentPadding = PaddingValues(horizontal = 14.dp, vertical = 6.dp)
                ) {
                    Icon(Icons.Rounded.PersonAdd, null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("Add User", fontWeight = FontWeight.Bold, fontSize = 13.sp)
                }
            }
        }

        // Section Tabs
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 4.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            listOf("Library", "NAS Sources", "Users").forEachIndexed { idx, label ->
                val selected = activeTab == idx
                Box(
                    modifier = Modifier
                        .clip(CircleShape)
                        .background(if (selected) Color.White else SpotifyElevated)
                        .clickable { activeTab = idx }
                        .padding(horizontal = 16.dp, vertical = 8.dp)
                ) {
                    Text(
                        label,
                        color = if (selected) Color.Black else Color.White,
                        fontWeight = FontWeight.Bold,
                        fontSize = 13.sp
                    )
                }
            }
        }

        if (errorBanner != null) {
            Surface(
                color = SpotifyDanger.copy(alpha = 0.16f),
                shape = RoundedCornerShape(10.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 6.dp)
            ) {
                Row(
                    modifier = Modifier.padding(12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text(errorBanner!!, color = Color(0xFFFFB4AB), fontSize = 12.sp, modifier = Modifier.weight(1f))
                    IconButton(onClick = { errorBanner = null }, modifier = Modifier.size(24.dp)) {
                        Icon(Icons.Rounded.Close, "Dismiss", tint = Color(0xFFFFB4AB), modifier = Modifier.size(16.dp))
                    }
                }
            }
        }

        if (loading) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = SpotifyGreen)
            }
        } else {
            when (activeTab) {
                0 -> AdminLibraryTab(
                    statsResp = statsResp,
                    scanStatus = scanStatus,
                    onQuickScan = {
                        scope.launch {
                            runCatching { api.triggerScan(false) }
                                .onSuccess {
                                    scanStatus = it.status
                                    onMessage("Quick library scan started")
                                }
                                .onFailure { errorBanner = it.message }
                        }
                    },
                    onFullRescan = {
                        scope.launch {
                            runCatching { api.triggerScan(true) }
                                .onSuccess {
                                    scanStatus = it.status
                                    onMessage("Full library rescan started")
                                }
                                .onFailure { errorBanner = it.message }
                        }
                    },
                    onEnrich = {
                        scope.launch {
                            runCatching { api.triggerEnrich() }
                                .onSuccess { onMessage("Artwork & metadata discovery started") }
                                .onFailure { errorBanner = it.message }
                        }
                    }
                )

                1 -> AdminSourcesTab(
                    sources = sources,
                    defaultDir = defaultDir,
                    isScanning = scanStatus?.scanning == true,
                    onSyncSource = { src ->
                        scope.launch {
                            runCatching { api.adminScanSource(src.id, false) }
                                .onSuccess {
                                    scanStatus = it.status
                                    onMessage("Syncing ${src.name}...")
                                }
                                .onFailure { errorBanner = it.message }
                        }
                    },
                    onEditSource = { src ->
                        editingSource = src
                        showSourceDialog = true
                    },
                    onDeleteSource = { src -> confirmDeleteSource = src }
                )

                2 -> AdminUsersTab(
                    users = users,
                    currentUserId = currentUser?.id.orEmpty(),
                    onEditUser = { u ->
                        editingUser = u
                        showUserDialog = true
                    },
                    onReset2FA = { u -> confirmReset2FAUser = u },
                    onRevokeSessions = { u ->
                        scope.launch {
                            runCatching { api.adminRevokeUserSessions(u.id) }
                                .onSuccess { onMessage("Signed out all sessions for ${u.username}") }
                                .onFailure { errorBanner = it.message }
                        }
                    },
                    onDeleteUser = { u -> confirmDeleteUser = u }
                )
            }
        }
    }

    // Add / Edit NAS Source Dialog
    if (showSourceDialog) {
        SourceEditorDialog(
            api = api,
            existing = editingSource,
            onDismiss = { showSourceDialog = false },
            onSaved = { msg ->
                showSourceDialog = false
                onMessage(msg)
                scope.launch {
                    refreshSources()
                    refreshStats()
                }
            }
        )
    }

    // Delete Source Confirmation
    confirmDeleteSource?.let { src ->
        AlertDialog(
            onDismissRequest = { confirmDeleteSource = null },
            containerColor = SpotifyElevated,
            title = { Text("Remove Music Source?", color = Color.White, fontWeight = FontWeight.Bold) },
            text = {
                Text(
                    "Remove \"${src.name}\" and its ${src.trackCount} indexed tracks from Sonora? Your files on the NAS will not be touched.",
                    color = SpotifySubdued,
                    fontSize = 14.sp
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    confirmDeleteSource = null
                    scope.launch {
                        runCatching { api.adminDeleteSource(src.id) }
                            .onSuccess {
                                onMessage("Removed ${src.name}")
                                refreshSources()
                                refreshStats()
                                onLibraryChanged()
                            }
                            .onFailure { errorBanner = it.message }
                    }
                }) { Text("Remove", color = SpotifyDanger, fontWeight = FontWeight.Bold) }
            },
            dismissButton = {
                TextButton(onClick = { confirmDeleteSource = null }) { Text("Cancel", color = SpotifySubdued) }
            }
        )
    }

    // Add / Edit User Dialog
    if (showUserDialog) {
        UserEditorDialog(
            api = api,
            existing = editingUser,
            onDismiss = { showUserDialog = false },
            onSaved = { msg ->
                showUserDialog = false
                onMessage(msg)
                scope.launch { refreshUsers() }
            }
        )
    }

    // Reset 2FA Confirmation
    confirmReset2FAUser?.let { u ->
        AlertDialog(
            onDismissRequest = { confirmReset2FAUser = null },
            containerColor = SpotifyElevated,
            title = { Text("Reset 2FA?", color = Color.White, fontWeight = FontWeight.Bold) },
            text = {
                Text(
                    "Disable Two-Factor Authentication for \"${u.username}\" and sign them out of all devices?",
                    color = SpotifySubdued
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    confirmReset2FAUser = null
                    scope.launch {
                        runCatching { api.adminResetUser2FA(u.id) }
                            .onSuccess {
                                onMessage("Reset 2FA for ${u.username}")
                                refreshUsers()
                            }
                            .onFailure { errorBanner = it.message }
                    }
                }) { Text("Reset 2FA", color = SpotifyWarning, fontWeight = FontWeight.Bold) }
            },
            dismissButton = {
                TextButton(onClick = { confirmReset2FAUser = null }) { Text("Cancel", color = SpotifySubdued) }
            }
        )
    }

    // Delete User Confirmation
    confirmDeleteUser?.let { u ->
        AlertDialog(
            onDismissRequest = { confirmDeleteUser = null },
            containerColor = SpotifyElevated,
            title = { Text("Delete User?", color = Color.White, fontWeight = FontWeight.Bold) },
            text = {
                Text(
                    "Permanently delete \"${u.username}\" and their playlists?",
                    color = SpotifySubdued
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    confirmDeleteUser = null
                    scope.launch {
                        runCatching { api.adminDeleteUser(u.id) }
                            .onSuccess {
                                onMessage("Deleted user ${u.username}")
                                refreshUsers()
                            }
                            .onFailure { errorBanner = it.message }
                    }
                }) { Text("Delete", color = SpotifyDanger, fontWeight = FontWeight.Bold) }
            },
            dismissButton = {
                TextButton(onClick = { confirmDeleteUser = null }) { Text("Cancel", color = SpotifySubdued) }
            }
        )
    }
}

@Composable
private fun AdminLibraryTab(
    statsResp: StatsResponse?,
    scanStatus: ScanStatusDto?,
    onQuickScan: () -> Unit,
    onFullRescan: () -> Unit,
    onEnrich: () -> Unit
) {
    val st = statsResp?.stats ?: LibraryStatsDto()
    val scanning = scanStatus?.scanning == true

    LazyColumn(
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 140.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        item {
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                StatCard("Tracks", "${st.tracks}", Modifier.weight(1f))
                StatCard("Albums", "${st.albums}", Modifier.weight(1f))
            }
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                StatCard("Artists", "${st.artists}", Modifier.weight(1f))
                StatCard("Storage", "${formatBytes(st.totalBytes)} • ${formatTotalTime(st.totalDuration)}", Modifier.weight(1f))
            }
        }

        if (scanning) {
            item {
                Surface(
                    color = SpotifyGreen.copy(alpha = 0.14f),
                    shape = RoundedCornerShape(12.dp),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Row(
                        modifier = Modifier.padding(14.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        CircularProgressIndicator(
                            color = SpotifyGreen,
                            strokeWidth = 2.5.dp,
                            modifier = Modifier.size(20.dp)
                        )
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                "Scanning (${scanStatus?.scannedFiles ?: 0} files checked)...",
                                color = SpotifyGreen,
                                fontWeight = FontWeight.Bold,
                                fontSize = 13.sp
                            )
                            if (!scanStatus?.currentFile.isNullOrBlank()) {
                                Text(
                                    scanStatus?.currentFile.orEmpty(),
                                    color = SpotifySubdued,
                                    fontSize = 11.sp,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis
                                )
                            }
                        }
                    }
                }
            }
        }

        item {
            Surface(color = SpotifyCard, shape = RoundedCornerShape(14.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("Library Actions", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                    Text(
                        "Default local music dir: ${statsResp?.musicDir?.ifBlank { "/music" } ?: "/music"}",
                        color = SpotifySubdued,
                        fontSize = 12.sp
                    )
                    Button(
                        onClick = onQuickScan,
                        enabled = !scanning,
                        colors = ButtonDefaults.buttonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                        shape = CircleShape,
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Icon(Icons.Rounded.Refresh, null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("Quick Scan (New & Changed)", fontWeight = FontWeight.Bold)
                    }
                    OutlinedButton(
                        onClick = onFullRescan,
                        enabled = !scanning,
                        shape = CircleShape,
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Icon(Icons.Rounded.Sync, null, tint = Color.White, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("Full Library Rescan", color = Color.White, fontWeight = FontWeight.SemiBold)
                    }
                    OutlinedButton(
                        onClick = onEnrich,
                        shape = CircleShape,
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Icon(Icons.Rounded.AutoAwesome, null, tint = SpotifyGreen, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("Auto-Discover Missing Art & Metadata", color = Color.White, fontWeight = FontWeight.SemiBold)
                    }
                }
            }
        }
    }
}

@Composable
private fun StatCard(label: String, value: String, modifier: Modifier = Modifier) {
    Surface(color = SpotifyCard, shape = RoundedCornerShape(12.dp), modifier = modifier) {
        Column(Modifier.padding(14.dp)) {
            Text(value, color = Color.White, fontWeight = FontWeight.Black, fontSize = 19.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(label, color = SpotifySubdued, fontSize = 12.sp)
        }
    }
}

@Composable
private fun AdminSourcesTab(
    sources: List<MusicSourceDto>,
    defaultDir: String,
    isScanning: Boolean,
    onSyncSource: (MusicSourceDto) -> Unit,
    onEditSource: (MusicSourceDto) -> Unit,
    onDeleteSource: (MusicSourceDto) -> Unit
) {
    LazyColumn(
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 140.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        if (sources.isEmpty()) {
            item {
                Surface(color = SpotifyCard, shape = RoundedCornerShape(14.dp), modifier = Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(20.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                        Icon(Icons.Rounded.Storage, null, tint = SpotifySubdued, modifier = Modifier.size(36.dp))
                        Spacer(Modifier.height(10.dp))
                        Text("No NAS Shares Added Yet", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                        Spacer(Modifier.height(4.dp))
                        Text(
                            "Tap \"Add NAS\" above to connect an SMB/CIFS share or local/NFS folder. Default dir: ${defaultDir.ifBlank { "/music" }}",
                            color = SpotifySubdued,
                            fontSize = 12.sp
                        )
                    }
                }
            }
        }

        items(sources, key = { it.id }) { src ->
            Surface(color = SpotifyCard, shape = RoundedCornerShape(14.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween, modifier = Modifier.fillMaxWidth()) {
                        Column(Modifier.weight(1f)) {
                            Text(src.name, color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                            val target = if (src.type == "smb") {
                                "smb://${src.host}:${src.port}/${src.share}${if (src.subpath.isNotBlank()) "/${src.subpath}" else ""}"
                            } else src.localPath
                            Text(target, color = SpotifySubdued, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        StatusPill(
                            if (src.syncMode == "mirror") "Mirror" else "Direct Stream",
                            if (src.syncMode == "mirror") Color(0xFF38BDF8) else SpotifyGreen
                        )
                    }

                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text("${src.trackCount} tracks", color = SpotifySubdued, fontSize = 12.sp)
                        if (!src.enabled) {
                            StatusPill("Disabled", SpotifyWarning)
                        }
                    }

                    if (src.lastError.isNotBlank()) {
                        Text("Last error: ${src.lastError}", color = SpotifyDanger, fontSize = 11.sp)
                    }

                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        FilledTonalButton(
                            onClick = { onSyncSource(src) },
                            enabled = !isScanning,
                            shape = CircleShape,
                            contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp)
                        ) {
                            Icon(Icons.Rounded.Sync, null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Sync", fontSize = 12.sp)
                        }
                        OutlinedButton(
                            onClick = { onEditSource(src) },
                            shape = CircleShape,
                            contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp)
                        ) {
                            Icon(Icons.Rounded.Edit, null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Edit", fontSize = 12.sp)
                        }
                        Spacer(Modifier.weight(1f))
                        IconButton(onClick = { onDeleteSource(src) }) {
                            Icon(Icons.Rounded.DeleteOutline, "Remove", tint = SpotifyDanger)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun AdminUsersTab(
    users: List<UserDto>,
    currentUserId: String,
    onEditUser: (UserDto) -> Unit,
    onReset2FA: (UserDto) -> Unit,
    onRevokeSessions: (UserDto) -> Unit,
    onDeleteUser: (UserDto) -> Unit
) {
    LazyColumn(
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 140.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        items(users, key = { it.id }) { u ->
            val isSelf = u.id == currentUserId
            Surface(color = SpotifyCard, shape = RoundedCornerShape(14.dp), modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Box(
                            modifier = Modifier
                                .size(40.dp)
                                .clip(CircleShape)
                                .background(if (u.isAdmin) SpotifyGreen else SpotifyElevated),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(
                                (u.displayName.ifBlank { u.username }).take(1).uppercase(),
                                color = if (u.isAdmin) Color.Black else Color.White,
                                fontWeight = FontWeight.Black
                            )
                        }
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                u.displayName.ifBlank { u.username } + if (isSelf) " (You)" else "",
                                color = Color.White,
                                fontWeight = FontWeight.Bold,
                                fontSize = 15.sp
                            )
                            Text("@${u.username}", color = SpotifySubdued, fontSize = 12.sp)
                        }
                        RolePill(u.role)
                    }

                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        StatusPill(if (u.isActive) "Active" else "Suspended", if (u.isActive) SpotifyGreen else SpotifyDanger)
                        if (u.totpEnabled) StatusPill("2FA", SpotifyGreen)
                        if (!u.canDownload) StatusPill("192k Cap", SpotifyWarning)
                        if (!u.canManagePlaylists) StatusPill("No Playlists", SpotifySubdued)
                    }

                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                        OutlinedButton(
                            onClick = { onEditUser(u) },
                            shape = CircleShape,
                            contentPadding = PaddingValues(horizontal = 12.dp, vertical = 4.dp)
                        ) {
                            Icon(Icons.Rounded.Edit, null, modifier = Modifier.size(15.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Edit", fontSize = 12.sp)
                        }
                        if (u.totpEnabled) {
                            IconButton(onClick = { onReset2FA(u) }) {
                                Icon(Icons.Rounded.KeyOff, "Reset 2FA", tint = SpotifyWarning)
                            }
                        }
                        IconButton(onClick = { onRevokeSessions(u) }) {
                            Icon(Icons.Rounded.Logout, "Revoke Sessions", tint = Color(0xFF38BDF8))
                        }
                        if (!isSelf) {
                            Spacer(Modifier.weight(1f))
                            IconButton(onClick = { onDeleteUser(u) }) {
                                Icon(Icons.Rounded.DeleteOutline, "Delete User", tint = SpotifyDanger)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun SourceEditorDialog(
    api: SonoraApi,
    existing: MusicSourceDto?,
    onDismiss: () -> Unit,
    onSaved: (String) -> Unit
) {
    val scope = rememberCoroutineScope()
    var name by remember { mutableStateOf(existing?.name ?: "") }
    var type by remember { mutableStateOf(existing?.type ?: "smb") }
    var syncMode by remember { mutableStateOf(existing?.syncMode ?: "stream") }
    var host by remember { mutableStateOf(existing?.host ?: "") }
    var port by remember { mutableStateOf((existing?.port ?: 445).toString()) }
    var share by remember { mutableStateOf(existing?.share ?: "") }
    var subpath by remember { mutableStateOf(existing?.subpath ?: "") }
    var username by remember { mutableStateOf(existing?.username ?: "") }
    var password by remember { mutableStateOf("") }
    var domain by remember { mutableStateOf(existing?.domain ?: "") }
    var localPath by remember { mutableStateOf(existing?.localPath ?: "") }
    var enabled by remember { mutableStateOf(existing?.enabled ?: true) }

    var testing by remember { mutableStateOf(false) }
    var saving by remember { mutableStateOf(false) }
    var statusMsg by remember { mutableStateOf<String?>(null) }
    var isError by remember { mutableStateOf(false) }

    fun buildPayload() = AdminSourcePayload(
        name = name.trim(),
        type = type,
        syncMode = syncMode,
        localPath = localPath.trim(),
        host = host.trim(),
        port = port.toIntOrNull() ?: 445,
        share = share.trim(),
        subpath = subpath.trim(),
        username = username.trim(),
        password = password,
        domain = domain.trim(),
        enabled = enabled,
        scanNow = true
    )

    AlertDialog(
        onDismissRequest = { if (!saving) onDismiss() },
        containerColor = SpotifyElevated,
        title = {
            Text(
                if (existing == null) "Add Music Source" else "Edit ${existing.name}",
                color = Color.White,
                fontWeight = FontWeight.Bold
            )
        },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    FilterChip(selected = type == "smb", onClick = { type = "smb" }, label = { Text("SMB / NAS") })
                    FilterChip(selected = type == "local", onClick = { type = "local" }, label = { Text("Local / NFS") })
                }

                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("Display Name") },
                    placeholder = { Text("Home NAS — Music") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )

                if (type == "smb") {
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        OutlinedTextField(
                            value = host,
                            onValueChange = { host = it },
                            label = { Text("NAS Host / IP") },
                            singleLine = true,
                            modifier = Modifier.weight(2f)
                        )
                        OutlinedTextField(
                            value = port,
                            onValueChange = { port = it.filter(Char::isDigit) },
                            label = { Text("Port") },
                            singleLine = true,
                            modifier = Modifier.weight(1f)
                        )
                    }
                    OutlinedTextField(
                        value = share,
                        onValueChange = { share = it },
                        label = { Text("Share Name") },
                        placeholder = { Text("music") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = subpath,
                        onValueChange = { subpath = it },
                        label = { Text("Subfolder (optional)") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = username,
                        onValueChange = { username = it },
                        label = { Text("NAS Username") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = password,
                        onValueChange = { password = it },
                        label = { Text(if (existing?.hasPassword == true) "Password (leave blank to keep)" else "NAS Password") },
                        visualTransformation = PasswordVisualTransformation(),
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                    OutlinedTextField(
                        value = domain,
                        onValueChange = { domain = it },
                        label = { Text("Domain (optional)") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )

                    Text("Sync Mode", color = SpotifySubdued, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        FilterChip(
                            selected = syncMode == "stream",
                            onClick = { syncMode = "stream" },
                            label = { Text("Direct Stream") }
                        )
                        FilterChip(
                            selected = syncMode == "mirror",
                            onClick = { syncMode = "mirror" },
                            label = { Text("Mirror Copy") }
                        )
                    }
                } else {
                    OutlinedTextField(
                        value = localPath,
                        onValueChange = { localPath = it },
                        label = { Text("Server Folder Path") },
                        placeholder = { Text("/mnt/nas/music") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }

                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween, modifier = Modifier.fillMaxWidth()) {
                    Text("Enabled", color = Color.White, fontSize = 14.sp)
                    Switch(checked = enabled, onCheckedChange = { enabled = it })
                }

                if (statusMsg != null) {
                    Text(
                        statusMsg!!,
                        color = if (isError) SpotifyDanger else SpotifyGreen,
                        fontSize = 12.sp
                    )
                }

                OutlinedButton(
                    enabled = !testing && !saving,
                    onClick = {
                        testing = true
                        statusMsg = null
                        scope.launch {
                            runCatching { api.adminTestSource(buildPayload()) }
                                .onSuccess {
                                    isError = !it.ok
                                    statusMsg = it.message.ifBlank { if (it.ok) "Connection succeeded" else "Connection failed" }
                                }
                                .onFailure {
                                    isError = true
                                    statusMsg = it.message ?: "Test failed"
                                }
                            testing = false
                        }
                    },
                    shape = CircleShape,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Text(if (testing) "Testing..." else "Test Connection", color = Color.White)
                }
            }
        },
        confirmButton = {
            TextButton(
                enabled = !saving && name.isNotBlank(),
                onClick = {
                    saving = true
                    statusMsg = null
                    scope.launch {
                        val res = runCatching {
                            if (existing == null) api.adminCreateSource(buildPayload())
                            else api.adminUpdateSource(existing.id, buildPayload())
                        }
                        res.onSuccess {
                            onSaved(if (existing == null) "Added source & started sync" else "Updated ${it.name}")
                        }.onFailure {
                            isError = true
                            statusMsg = it.message ?: "Failed to save source"
                            saving = false
                        }
                    }
                }
            ) {
                Text(if (saving) "Saving..." else "Save & Sync", color = SpotifyGreen, fontWeight = FontWeight.Bold)
            }
        },
        dismissButton = {
            TextButton(enabled = !saving, onClick = onDismiss) { Text("Cancel", color = SpotifySubdued) }
        }
    )
}

@Composable
private fun UserEditorDialog(
    api: SonoraApi,
    existing: UserDto?,
    onDismiss: () -> Unit,
    onSaved: (String) -> Unit
) {
    val scope = rememberCoroutineScope()
    var username by remember { mutableStateOf(existing?.username ?: "") }
    var displayName by remember { mutableStateOf(existing?.displayName ?: "") }
    var password by remember { mutableStateOf("") }
    var role by remember { mutableStateOf(existing?.role ?: "listener") }
    var isActive by remember { mutableStateOf(existing?.isActive ?: true) }
    var canStream by remember { mutableStateOf(existing?.canStream ?: true) }
    var canManagePlaylists by remember { mutableStateOf(existing?.canManagePlaylists ?: true) }
    var canDownload by remember { mutableStateOf(existing?.canDownload ?: true) }

    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }

    AlertDialog(
        onDismissRequest = { if (!saving) onDismiss() },
        containerColor = SpotifyElevated,
        title = {
            Text(
                if (existing == null) "Add User" else "Edit ${existing.username}",
                color = Color.White,
                fontWeight = FontWeight.Bold
            )
        },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                if (existing == null) {
                    OutlinedTextField(
                        value = username,
                        onValueChange = { username = it },
                        label = { Text("Username") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                OutlinedTextField(
                    value = displayName,
                    onValueChange = { displayName = it },
                    label = { Text("Display Name") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    label = { Text(if (existing == null) "Password (8+ chars)" else "Reset Password (optional)") },
                    visualTransformation = PasswordVisualTransformation(),
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )

                Text("Role", color = SpotifySubdued, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    listOf("listener", "curator", "admin").forEach { r ->
                        FilterChip(
                            selected = role == r,
                            onClick = { role = r },
                            label = { Text(r.replaceFirstChar { it.uppercase() }) }
                        )
                    }
                }

                PermissionSwitch("Account Active", isActive) { isActive = it }
                PermissionSwitch("Allow Audio Streaming", canStream) { canStream = it }
                PermissionSwitch("Allow Playlists", canManagePlaylists) { canManagePlaylists = it }
                PermissionSwitch("Allow Lossless Quality", canDownload) { canDownload = it }

                if (error != null) {
                    Text(error!!, color = SpotifyDanger, fontSize = 12.sp)
                }
            }
        },
        confirmButton = {
            val valid = if (existing == null) username.trim().length >= 2 && password.length >= 8 else true
            TextButton(
                enabled = !saving && valid,
                onClick = {
                    saving = true
                    error = null
                    scope.launch {
                        val res = runCatching {
                            if (existing == null) {
                                api.adminCreateUser(
                                    AdminCreateUserRequest(
                                        username = username.trim(),
                                        displayName = displayName.trim().ifBlank { username.trim() },
                                        password = password,
                                        role = role,
                                        isActive = isActive,
                                        canStream = canStream,
                                        canManagePlaylists = canManagePlaylists,
                                        canDownload = canDownload
                                    )
                                )
                            } else {
                                api.adminUpdateUser(
                                    existing.id,
                                    AdminUpdateUserRequest(
                                        displayName = displayName.trim().ifBlank { existing.displayName },
                                        role = role,
                                        isActive = isActive,
                                        canStream = canStream,
                                        canManagePlaylists = canManagePlaylists,
                                        canDownload = canDownload,
                                        newPassword = password.takeIf { it.isNotBlank() }
                                    )
                                )
                            }
                        }
                        res.onSuccess {
                            onSaved(if (existing == null) "Created user ${it.username}" else "Updated ${it.username}")
                        }.onFailure {
                            error = it.message ?: "Save failed"
                            saving = false
                        }
                    }
                }
            ) {
                Text(if (saving) "Saving..." else "Save", color = SpotifyGreen, fontWeight = FontWeight.Bold)
            }
        },
        dismissButton = {
            TextButton(enabled = !saving, onClick = onDismiss) { Text("Cancel", color = SpotifySubdued) }
        }
    )
}

@Composable
private fun PermissionSwitch(label: String, checked: Boolean, onCheckedChange: (Boolean) -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Text(label, color = Color.White, fontSize = 13.sp)
        Switch(checked = checked, onCheckedChange = onCheckedChange)
    }
}
