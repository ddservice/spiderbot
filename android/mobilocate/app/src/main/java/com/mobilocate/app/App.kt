package com.mobilocate.app

import android.app.Application
import android.content.Context

/**
 * Holds the application context so Api and LocationService can reach shared
 * preferences without being handed a Context everywhere.
 */
class App : Application() {
    override fun onCreate() {
        super.onCreate()
        context = applicationContext
    }

    companion object {
        lateinit var context: Context
            private set
    }
}