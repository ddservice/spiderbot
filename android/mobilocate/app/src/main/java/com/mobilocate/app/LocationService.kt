package com.mobilocate.app

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.BatteryManager
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.provider.Settings
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import org.json.JSONObject
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

/**
 * Foreground location reporting.
 *
 * A foreground service with a visible notification is the only way Android lets an app
 * receive location continuously; a background service is suspended within minutes. The
 * notification is therefore not a bug — it is the price of the feature working, and it
 * says what the app is doing.
 *
 * Two behaviours are worth knowing:
 *
 *  - The watchdog notices when location is switched off and records it with a
 *    timestamp, so "who turned it off and when" is answerable.
 *  - When the app was granted WRITE_SECURE_SETTINGS (see the README), the watchdog can
 *    switch location back on without a prompt. Without that grant it can only record
 *    the fact and ask the user, which is what a normal app is limited to.
 */
class LocationService : Service() {

    private lateinit var api: Api
    private lateinit var lm: LocationManager
    private val handler = Handler(Looper.getMainLooper())
    private var locationOffSince: Long? = null
    private var lastUpload = 0L

    private val listener = LocationListener { location -> report(location) }

    override fun onCreate() {
        super.onCreate()
        api = Api(BuildConfig.BASE_URL)
        lm = getSystemService(Context.LOCATION_SERVICE) as LocationManager
        startForeground(NOTIFICATION_ID, buildNotification("กำลังรายงานตำแหน่ง"))
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (!api.isPaired) {
            stopSelf()
            return START_NOT_STICKY
        }
        requestUpdates()
        handler.post(watchdog)
        return START_STICKY
    }

    private fun requestUpdates() {
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_FINE_LOCATION)
            != PackageManager.PERMISSION_GRANTED
        ) {
            return
        }
        runCatching {
            lm.requestLocationUpdates(
                LocationManager.GPS_PROVIDER, MIN_TIME_MS, MIN_DISTANCE_M, listener, Looper.getMainLooper()
            )
        }
        runCatching {
            lm.requestLocationUpdates(
                LocationManager.NETWORK_PROVIDER, MIN_TIME_MS, MIN_DISTANCE_M, listener, Looper.getMainLooper()
            )
        }
    }

    private fun report(location: Location) {
        val now = System.currentTimeMillis()
        // One upload every few seconds is enough for a track; the panel does not need
        // every single fix, and the battery does not want it.
        if (now - lastUpload < UPLOAD_INTERVAL_MS) return
        lastUpload = now

        Api.async(
            {
                api.push(
                    lat = location.latitude,
                    lng = location.longitude,
                    accuracy = location.accuracy,
                    speed = if (location.hasSpeed()) location.speed else 0f,
                    altitude = if (location.hasAltitude()) location.altitude else 0.0,
                    provider = location.provider ?: "unknown",
                    battery = batteryPercent(),
                    timestamp = now
                ).getOrThrow()
            },
            { /* a failed upload is retried by the next fix */ }
        )
    }

    /** Watches location state and records it when it changes. */
    private val watchdog = object : Runnable {
        override fun run() {
            val enabled = lm.isProviderEnabled(LocationManager.GPS_PROVIDER) ||
                lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER)

            if (!enabled) {
                if (locationOffSince == null) {
                    locationOffSince = System.currentTimeMillis()
                    recordStateChange("location_off", locationOffSince!!)
                    tryRestore()
                }
            } else if (locationOffSince != null) {
                val offAt = locationOffSince ?: 0L
                locationOffSince = null
                recordStateChange("location_on", System.currentTimeMillis(), offAt)
                requestUpdates()
            }

            handler.postDelayed(this, WATCHDOG_MS)
        }
    }

    private fun recordStateChange(kind: String, at: Long, offAt: Long? = null) {
        val formatter = SimpleDateFormat("yyyy-MM-dd HH:mm:ss", Locale.US)
        val payload = JSONObject()
            .put("event", kind)
            .put("at", formatter.format(Date(at)))
            .put("timestamp", at)
        if (offAt != null) {
            payload.put("off_since", formatter.format(Date(offAt)))
            payload.put("off_minutes", (at - offAt) / 60_000)
        }
        Api.async({ api.report("location_state", payload) }, {})
    }

    /**
     * Tries to switch location back on.
     *
     * This is the prepared path only. WRITE_SECURE_SETTINGS is granted with adb, and
     * without it the write throws SecurityException — caught here rather than crashing,
     * because most installs will not have it.
     */
    private fun tryRestore() {
        if (!SETTINGS_WRITABLE) return
        runCatching {
            Settings.Secure.putInt(
                contentResolver,
                Settings.Secure.LOCATION_MODE,
                Settings.Secure.LOCATION_MODE_HIGH_ACCURACY
            )
        }
    }

    private fun batteryPercent(): Int {
        val bm = getSystemService(Context.BATTERY_SERVICE) as BatteryManager
        return bm.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)
    }

    private fun buildNotification(text: String): Notification {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                CHANNEL_ID, "ตำแหน่ง", NotificationManager.IMPORTANCE_LOW
            ).apply { setShowBadge(false) }
            (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager)
                .createNotificationChannel(channel)
        }

        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )

        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setContentTitle("MobiLocate")
            .setContentText(text)
            .setSmallIcon(android.R.drawable.ic_menu_mylocation)
            .setOngoing(true)
            .setContentIntent(open)
            .build()
    }

    override fun onDestroy() {
        handler.removeCallbacksAndMessages(null)
        runCatching { lm.removeUpdates(listener) }
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    companion object {
        private const val CHANNEL_ID = "mobilocate_location"
        private const val NOTIFICATION_ID = 4711
        private const val MIN_TIME_MS = 5_000L
        private const val MIN_DISTANCE_M = 10f
        private const val UPLOAD_INTERVAL_MS = 8_000L
        private const val WATCHDOG_MS = 20_000L

        /** True when the app was prepared with adb (see README). */
        val SETTINGS_WRITABLE: Boolean
            get() = runCatching {
                val pm = App.context.packageManager
                pm.checkPermission(
                    android.Manifest.permission.WRITE_SECURE_SETTINGS, App.context.packageName
                ) == PackageManager.PERMISSION_GRANTED
            }.getOrDefault(false)

        fun start(context: Context) {
            val intent = Intent(context, LocationService::class.java)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                context.startForegroundService(intent)
            } else {
                context.startService(intent)
            }
        }

        fun stop(context: Context) {
            context.stopService(Intent(context, LocationService::class.java))
        }
    }
}
