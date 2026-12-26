package com.sonora.music

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import com.sonora.music.data.SessionStore
import com.sonora.music.data.SonoraApi
import com.sonora.music.playback.PlayerController
import com.sonora.music.ui.SonoraApp

class MainActivity : ComponentActivity() {
    private lateinit var playerController: PlayerController

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        // Request notification permission on Android 13+ so media controls appear cleanly
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS)
                != PackageManager.PERMISSION_GRANTED
            ) {
                ActivityCompat.requestPermissions(
                    this,
                    arrayOf(Manifest.permission.POST_NOTIFICATIONS),
                    100
                )
            }
        }

        val session = SessionStore(applicationContext)
        val api = SonoraApi(session)
        playerController = PlayerController(applicationContext, api)

        setContent {
            SonoraApp(
                session = session,
                api = api,
                player = playerController
            )
        }
    }

    override fun onDestroy() {
        if (::playerController.isInitialized) {
            playerController.release()
        }
        super.onDestroy()
    }
}
