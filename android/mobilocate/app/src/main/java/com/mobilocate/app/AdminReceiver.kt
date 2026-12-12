package com.mobilocate.app

import android.app.admin.DeviceAdminReceiver

/**
 * Device-admin hook.
 *
 * It exists so the app can be made a device administrator when the phone has been
 * prepared. It intentionally implements no destructive policy: this client reports
 * location, and a receiver that could wipe a phone would be a liability, not a feature.
 */
class AdminReceiver : DeviceAdminReceiver()