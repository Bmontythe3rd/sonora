package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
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
import com.sonora.music.data.SessionStore
import com.sonora.music.data.SonoraApi
import com.sonora.music.data.UserDto
import kotlinx.coroutines.launch

@Composable
fun SettingsScreen(
    session: SessionStore,
    api: SonoraApi,
    currentUser: UserDto?,
    onBack: () -> Unit,
    onOpenAdmin: () -> Unit,
    onLogout: () -> Unit,
    onMessage: (String) -> Unit
) {
    val scope = rememberCoroutineScope()
    var quality by remember { mutableStateOf(session.quality) }
    var streamFormat by remember { mutableStateOf(session.streamFormat) }

    var showChangePassword by remember { mutableStateOf(false) }
    var curPw by remember { mutableStateOf("") }
    var newPw by remember { mutableStateOf("") }
    var pwSaving by remember { mutableStateOf(false) }
    var pwError by remember { mutableStateOf<String?>(null) }

    val displayName = currentUser?.displayName?.ifBlank { currentUser.username }
        ?: session.username.ifBlank { "Account" }
    val isAdmin = currentUser?.isAdmin ?: session.isAdmin

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .background(SpotifySurface),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 140.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Back", tint = Color.White)
                }
                Spacer(Modifier.width(4.dp))
                Text("Account & Settings", fontSize = 22.sp, fontWeight = FontWeight.Black, color = Color.White)
            }
        }

        // Profile Summary Card
        item {
            Surface(
                color = SpotifyCard,
                shape = RoundedCornerShape(14.dp),
                modifier = Modifier.fillMaxWidth()
            ) {
                Row(
                    modifier = Modifier.padding(16.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Box(
                        modifier = Modifier
                            .size(52.dp)
                            .clip(CircleShape)
                            .background(SpotifyGreen),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(
                            displayName.take(1).uppercase(),
                            color = Color.Black,
                            fontWeight = FontWeight.Black,
                            fontSize = 22.sp
                        )
                    }
                    Spacer(Modifier.width(14.dp))
                    Column(Modifier.weight(1f)) {
                        Text(displayName, color = Color.White, fontWeight = FontWeight.Bold, fontSize = 17.sp)
                        if (!currentUser?.username.isNullOrBlank()) {
                            Text("@${currentUser?.username}", color = SpotifySubdued, fontSize = 12.sp)
                        }
                        Text(
                            session.serverUrl,
                            color = SpotifySubdued,
                            fontSize = 11.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.padding(top = 2.dp)
                        )
                        Spacer(Modifier.height(6.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            RolePill(currentUser?.role ?: if (isAdmin) "admin" else "listener")
                            if (currentUser?.totpEnabled == true) {
                                StatusPill("2FA Active", SpotifyGreen)
                            }
                        }
                    }
                }
            }
        }

        // Admin Console Entry (Admins only)
        if (isAdmin) {
            item {
                Surface(
                    color = SpotifyGreen.copy(alpha = 0.14f),
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { onOpenAdmin() }
                ) {
                    Row(
                        modifier = Modifier.padding(16.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(
                            modifier = Modifier
                                .size(44.dp)
                                .clip(RoundedCornerShape(10.dp))
                                .background(SpotifyGreen),
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.Rounded.AdminPanelSettings, null, tint = Color.Black)
                        }
                        Spacer(Modifier.width(14.dp))
                        Column(Modifier.weight(1f)) {
                            Text("Admin Console", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                            Text(
                                "Manage library scans, NAS shares, users & permissions",
                                color = SpotifySubdued,
                                fontSize = 12.sp
                            )
                        }
                        Icon(
                            Icons.AutoMirrored.Rounded.KeyboardArrowRight,
                            null,
                            tint = SpotifyGreen
                        )
                    }
                }
            }
        }

        // Audio Streaming Quality
        item {
            Surface(
                color = SpotifyCard,
                shape = RoundedCornerShape(14.dp),
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(Modifier.padding(16.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.GraphicEq, null, tint = SpotifyGreen, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("Audio Quality", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 16.sp)
                    }
                    Spacer(Modifier.height(4.dp))
                    Text(
                        if (currentUser?.canDownload == false)
                            "Your account is capped at 192 kbps by an administrator."
                        else
                            "Choose lossless direct play on Wi-Fi or FFmpeg transcoding for cellular.",
                        color = SpotifySubdued,
                        fontSize = 12.sp
                    )
                    Spacer(Modifier.height(8.dp))

                    listOf(
                        "original" to "Original (Lossless / Direct Play)",
                        "320" to "Very High (320 kbps)",
                        "256" to "High (256 kbps)",
                        "192" to "Normal (192 kbps)",
                        "128" to "Data Saver (128 kbps)"
                    ).forEach { (value, label) ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable {
                                    quality = value
                                    session.quality = value
                                    onMessage("Audio quality set to $label")
                                }
                                .padding(vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            RadioButton(
                                selected = quality == value,
                                onClick = {
                                    quality = value
                                    session.quality = value
                                    onMessage("Audio quality set to $label")
                                }
                            )
                            Spacer(Modifier.width(8.dp))
                            Text(label, color = Color.White, fontSize = 14.sp)
                        }
                    }

                    HorizontalDivider(color = Color.White.copy(alpha = 0.08f), modifier = Modifier.padding(vertical = 10.dp))

                    Text("Transcode Format", color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 14.sp)
                    Spacer(Modifier.height(8.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        listOf("mp3" to "MP3 (Compatible)", "opus" to "Opus (Efficient)").forEach { (fmt, label) ->
                            val selected = streamFormat == fmt
                            FilterChip(
                                selected = selected,
                                onClick = {
                                    streamFormat = fmt
                                    session.streamFormat = fmt
                                    onMessage("Transcode format set to ${fmt.uppercase()}")
                                },
                                label = { Text(label) }
                            )
                        }
                    }
                }
            }
        }

        // Security: Change Password
        item {
            Surface(
                color = SpotifyCard,
                shape = RoundedCornerShape(14.dp),
                modifier = Modifier.fillMaxWidth()
            ) {
                Column(Modifier.padding(16.dp)) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { showChangePassword = !showChangePassword },
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.Key, null, tint = SpotifySubdued, modifier = Modifier.size(20.dp))
                            Spacer(Modifier.width(8.dp))
                            Text("Change Password", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 15.sp)
                        }
                        Icon(
                            if (showChangePassword) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore,
                            null,
                            tint = SpotifySubdued
                        )
                    }

                    if (showChangePassword) {
                        Spacer(Modifier.height(12.dp))
                        if (pwError != null) {
                            Text(pwError!!, color = SpotifyDanger, fontSize = 12.sp, modifier = Modifier.padding(bottom = 8.dp))
                        }
                        OutlinedTextField(
                            value = curPw,
                            onValueChange = { curPw = it },
                            label = { Text("Current password") },
                            visualTransformation = PasswordVisualTransformation(),
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth()
                        )
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(
                            value = newPw,
                            onValueChange = { newPw = it },
                            label = { Text("New password (min 8 chars)") },
                            visualTransformation = PasswordVisualTransformation(),
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth()
                        )
                        Spacer(Modifier.height(12.dp))
                        Button(
                            enabled = !pwSaving && curPw.isNotBlank() && newPw.length >= 8,
                            onClick = {
                                pwSaving = true
                                pwError = null
                                scope.launch {
                                    runCatching { api.changePassword(curPw, newPw) }
                                        .onSuccess {
                                            curPw = ""
                                            newPw = ""
                                            showChangePassword = false
                                            onMessage("Password updated. Other sessions signed out.")
                                        }
                                        .onFailure { pwError = it.message ?: "Failed to update password" }
                                    pwSaving = false
                                }
                            },
                            colors = ButtonDefaults.buttonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                            shape = CircleShape
                        ) {
                            Text(if (pwSaving) "Updating..." else "Update Password", fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }

        // Sign Out
        item {
            OutlinedButton(
                onClick = onLogout,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(48.dp),
                shape = CircleShape
            ) {
                Icon(Icons.Rounded.Logout, null, tint = SpotifyDanger, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(8.dp))
                Text("Log Out", color = SpotifyDanger, fontWeight = FontWeight.Bold)
            }
        }
    }
}

@Composable
fun RolePill(role: String) {
    val (bg, fg) = when (role.lowercase()) {
        "admin" -> SpotifyGreen.copy(alpha = 0.2f) to SpotifyGreen
        "curator" -> Color(0xFF38BDF8).copy(alpha = 0.2f) to Color(0xFF38BDF8)
        else -> Color.White.copy(alpha = 0.12f) to SpotifySubdued
    }
    Box(
        modifier = Modifier
            .clip(CircleShape)
            .background(bg)
            .padding(horizontal = 10.dp, vertical = 3.dp)
    ) {
        Text(
            role.replaceFirstChar { it.uppercase() },
            color = fg,
            fontSize = 11.sp,
            fontWeight = FontWeight.Bold
        )
    }
}

@Composable
fun StatusPill(label: String, color: Color) {
    Box(
        modifier = Modifier
            .clip(CircleShape)
            .background(color.copy(alpha = 0.18f))
            .padding(horizontal = 10.dp, vertical = 3.dp)
    ) {
        Text(label, color = color, fontSize = 11.sp, fontWeight = FontWeight.Bold)
    }
}
