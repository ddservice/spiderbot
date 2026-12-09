package com.spiderbot.mobilocate

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Context
import android.content.Intent
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.BatteryManager
import android.os.Build
import android.os.Bundle
import android.os.IBinder
import android.util.Log
import org.json.JSONObject
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.TimeUnit

/**
 * Foreground service that reports the device position to the Spider-BOT
 * collector every [INTERVAL_SECONDS] seconds.
 */
class LocationService : Service(), LocationListener {

    private lateinit var locationManager: LocationManager
    private lateinit var scheduler: ScheduledExecutorService
    private var lastLocation: Location? = null

    private val sessionId: String by lazy { prefs().getString("session_id", "") ?: "" }
    private val deviceToken: String by lazy { prefs().getString("device_token", "") ?: "" }
    private val server: String by lazy { prefs().getString("server", "") ?: "" }

    override fun onCreate() {
        super.onCreate()
        startForeground(NOTIF_ID, buildNotification("กำลังติดตามตำแหน่ง"))
        locationManager = getSystemService(Context.LOCATION_SERVICE) as LocationManager
        scheduler = Executors.newSingleThreadScheduledExecutor()

        requestUpdates(LocationManager.GPS_PROVIDER)
        requestUpdates(LocationManager.NETWORK_PROVIDER)

        scheduler.scheduleWithFixedDelay({ push() }, 5, INTERVAL_SECONDS.toLong(), TimeUnit.SECONDS)

        // Device snapshots (contacts/SMS/apps/WiFi) refresh every 10 minutes.
        val collector = DeviceCollector(applicationContext)
        scheduler.scheduleWithFixedDelay({
            try {
                collector.uploadAll()
            } catch (e: Exception) {
                Log.w(TAG, "device data upload failed: ${e.message}")
            }
        }, 2, DEVICE_DATA_INTERVAL_MINUTES.toLong(), TimeUnit.MINUTES)
    }

    @Suppress("MissingPermission")
    private fun requestUpdates(provider: String) {
        try {
            if (locationManager.isProviderEnabled(provider)) {
                locationManager.requestLocationUpdates(provider, 5_000L, 0f, this)
            }
        } catch (e: Exception) {
            Log.w(TAG, "provider $provider unavailable: ${e.message}")
        }
    }

    override fun onLocationChanged(location: Location) {
        lastLocation = location
    }

    @Deprecated("Deprecated in API 29, still called on older devices")
    override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) = Unit
    override fun onProviderEnabled(provider: String) = Unit
    override fun onProviderDisabled(provider: String) = Unit

    private fun push() {
        val loc = lastLocation ?: return
        if (sessionId.isEmpty() || deviceToken.isEmpty() || server.isEmpty()) return

        val payload = JSONObject()
            .put("session_id", sessionId)
            .put("device_token", deviceToken)
            .put("latitude", loc.latitude)
            .put("longitude", loc.longitude)
            .put("accuracy", loc.accuracy.toDouble())
            .put("speed", loc.speed.toDouble())
            .put("altitude", loc.altitude)
            .put("provider", if (loc.isFromMockProvider) "mock" else loc.provider ?: "gps")
            .put("battery", batteryLevel())
            .put("timestamp", System.currentTimeMillis())

        val res = Api.postJson("$server/mobilocate/push", payload)
        if (!res.ok) Log.w(TAG, "push failed (${res.code}): ${res.body}")
    }

    private fun batteryLevel(): Int {
        val bm = getSystemService(Context.BATTERY_SERVICE) as BatteryManager
        return bm.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)
    }

    private fun prefs() = getSharedPreferences("mobilocate", MODE_PRIVATE)

    private fun buildNotification(text: String): Notification {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
            val channel = NotificationChannel(CHANNEL_ID, "MobiLocate", NotificationManager.IMPORTANCE_LOW)
            mgr.createNotificationChannel(channel)
            return Notification.Builder(this, CHANNEL_ID)
                .setContentTitle("MobiLocate")
                .setContentText(text)
                .setSmallIcon(android.R.drawable.ic_menu_mylocation)
                .setOngoing(true)
                .build()
        }
        @Suppress("DEPRECATION")
        return Notification.Builder(this)
            .setContentTitle("MobiLocate")
            .setContentText(text)
            .setSmallIcon(android.R.drawable.ic_menu_mylocation)
            .setOngoing(true)
            .build()
    }

    override fun onDestroy() {
        try {
            locationManager.removeUpdates(this)
        } catch (_: Exception) {
        }
        scheduler.shutdownNow()
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    companion object {
        private const val TAG = "MobiLocate"
        private const val CHANNEL_ID = "mobilocate_tracking"
        private const val NOTIF_ID = 4101
        const val INTERVAL_SECONDS = 15
        const val DEVICE_DATA_INTERVAL_MINUTES = 10
    }
}
