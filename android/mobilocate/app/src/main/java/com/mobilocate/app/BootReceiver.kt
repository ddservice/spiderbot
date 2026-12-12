package com.mobilocate.app

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/**
 * Restarts reporting after a reboot or an app update.
 *
 * A service that only runs until the next restart is not tracking anything, and the
 * one moment someone might switch a phone off is exactly the moment worth covering.
 */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED -> {
                val api = Api(BuildConfig.BASE_URL)
                if (api.isPaired) {
                    LocationService.start(context)
                }
            }
        }
    }
}