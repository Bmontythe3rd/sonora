package com.sonora.music.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Album
import androidx.compose.material.icons.rounded.VerifiedUser
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.sonora.music.data.SessionStore
import com.sonora.music.data.SonoraApi
import kotlinx.coroutines.launch

@Composable
fun LoginScreen(
    session: SessionStore,
    api: SonoraApi,
    onLoggedIn: () -> Unit
) {
    var serverUrl by remember { mutableStateOf(session.serverUrl.ifBlank { "http://192.168.1.100:4533" }) }
    var username by remember { mutableStateOf(session.username) }
    var password by remember { mutableStateOf("") }
    var challengeToken by remember { mutableStateOf<String?>(null) }
    var totpCode by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Brush.verticalGradient(listOf(Color(0xFF1F1F1F), SpotifyBlack)))
            .padding(24.dp),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(20.dp))
                .background(SpotifySurface)
                .padding(24.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Box(
                modifier = Modifier
                    .size(64.dp)
                    .clip(CircleShape)
                    .background(SpotifyGreen),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = if (challengeToken != null) Icons.Rounded.VerifiedUser else Icons.Rounded.Album,
                    contentDescription = "Sonora",
                    tint = Color.Black,
                    modifier = Modifier.size(36.dp)
                )
            }

            Spacer(Modifier.height(16.dp))
            Text(
                text = if (challengeToken != null) "Two-Factor Verification" else "Connect to Sonora",
                fontSize = 24.sp,
                fontWeight = FontWeight.Black,
                color = Color.White
            )
            Spacer(Modifier.height(4.dp))
            Text(
                text = if (challengeToken != null) {
                    "Enter the 6-digit code from your authenticator app"
                } else {
                    "Stream your personal music server anywhere"
                },
                fontSize = 13.sp,
                color = SpotifySubdued
            )
            Spacer(Modifier.height(24.dp))

            if (error != null) {
                Text(
                    text = error!!,
                    color = Color(0xFFFF6B6B),
                    fontSize = 13.sp,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 12.dp)
                )
            }

            if (challengeToken != null) {
                OutlinedTextField(
                    value = totpCode,
                    onValueChange = { totpCode = it },
                    label = { Text("Authenticator or Recovery Code") },
                    placeholder = { Text("123456 or XXXX-XXXX") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                Spacer(Modifier.height(20.dp))
                Button(
                    onClick = {
                        error = null
                        busy = true
                        val token = challengeToken ?: return@Button
                        scope.launch {
                            runCatching {
                                api.verify2FA(serverUrl, token, totpCode)
                            }.onSuccess {
                                busy = false
                                onLoggedIn()
                            }.onFailure {
                                busy = false
                                error = it.message ?: "Invalid verification code"
                            }
                        }
                    },
                    enabled = !busy && totpCode.trim().length >= 6,
                    shape = CircleShape,
                    colors = ButtonDefaults.buttonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(50.dp)
                ) {
                    Text(
                        text = if (busy) "Verifying..." else "Verify & Sign In",
                        fontWeight = FontWeight.Bold,
                        fontSize = 15.sp
                    )
                }
                Spacer(Modifier.height(8.dp))
                TextButton(onClick = {
                    challengeToken = null
                    totpCode = ""
                    error = null
                }) {
                    Text("Back to password login", color = SpotifySubdued, fontSize = 13.sp)
                }
            } else {
                OutlinedTextField(
                    value = serverUrl,
                    onValueChange = { serverUrl = it },
                    label = { Text("Server URL") },
                    placeholder = { Text("http://192.168.1.50:4533") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    modifier = Modifier.fillMaxWidth()
                )
                Spacer(Modifier.height(12.dp))

                OutlinedTextField(
                    value = username,
                    onValueChange = { username = it },
                    label = { Text("Username") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                Spacer(Modifier.height(12.dp))

                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    label = { Text("Password") },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    modifier = Modifier.fillMaxWidth()
                )
                Spacer(Modifier.height(22.dp))

                Button(
                    onClick = {
                        error = null
                        busy = true
                        scope.launch {
                            runCatching {
                                api.login(serverUrl, username, password)
                            }.onSuccess { resp ->
                                busy = false
                                if (resp.requires2FA && resp.challengeToken.isNotBlank()) {
                                    challengeToken = resp.challengeToken
                                    totpCode = ""
                                } else {
                                    onLoggedIn()
                                }
                            }.onFailure {
                                busy = false
                                error = it.message ?: "Could not connect to server"
                            }
                        }
                    },
                    enabled = !busy && serverUrl.isNotBlank() && username.isNotBlank() && password.isNotBlank(),
                    shape = CircleShape,
                    colors = ButtonDefaults.buttonColors(containerColor = SpotifyGreen, contentColor = Color.Black),
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(50.dp)
                ) {
                    Text(
                        text = if (busy) "Connecting..." else "Log In",
                        fontWeight = FontWeight.Bold,
                        fontSize = 15.sp
                    )
                }
            }
        }
    }
}
