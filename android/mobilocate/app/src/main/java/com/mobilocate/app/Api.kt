package com.mobilocate.app

import android.content.Context
import android.content.SharedPreferences
import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.Executors

/**
 * The three server calls MobiLocate needs.
 *
 * No HTTP library: HttpURLConnection and org.json ship with the platform, so the app
 * has no third-party runtime dependency that can break a build or drift out of date.
 */
class Api(baseUrl: String) {
    private val base = baseUrl.trimEnd('/')

    private val prefs: SharedPreferences =
        App.context.getSharedPreferences("mobilocate", Context.MODE_PRIVATE)

    var sessionId: String?
        get() = prefs.getString("session_id", null)
        set(v) = prefs.edit().putString("session_id", v).apply()

    var deviceToken: String?
        get() = prefs.getString("device_token", null)
        set(v) = prefs.edit().putString("device_token", v).apply()

    val isPaired: Boolean
        get() = !sessionId.isNullOrEmpty() && !deviceToken.isNullOrEmpty()

    fun forget() {
        prefs.edit().remove("session_id").remove("device_token").apply()
    }

    /** pair exchanges a 6-digit code from the panel for a device token. */
    fun pair(code: String, deviceName: String, deviceModel: String): Result<Boolean> {
        val body = JSONObject()
            .put("code", code.trim())
            .put("device_name", deviceName)
            .put("device_model", deviceModel)

        return post("/mobilocate/pair", body, null).map { json ->
            val data = json.optJSONObject("data") ?: json
            val sid = data.optString("session_id", "")
            val token = data.optString("device_token", "")
            if (sid.isNotEmpty() && token.isNotEmpty()) {
                sessionId = sid
                deviceToken = token
                true
            } else {
                throw IllegalStateException("pairing response missing session_id or device_token")
            }
        }
    }

    /** push reports one location fix. */
    fun push(
        lat: Double,
        lng: Double,
        accuracy: Float,
        speed: Float,
        altitude: Double,
        provider: String,
        battery: Int,
        timestamp: Long
    ): Result<Boolean> {
        val body = JSONObject()
            .put("session_id", sessionId ?: throw IllegalStateException("not paired"))
            .put("device_token", deviceToken ?: "")
            .put("latitude", lat)
            .put("longitude", lng)
            .put("accuracy", accuracy.toDouble())
            .put("speed", speed.toDouble())
            .put("altitude", altitude)
            .put("provider", provider)
            .put("battery", battery)
            .put("timestamp", timestamp)

        return post("/mobilocate/push", body, deviceToken).map { true }
    }

    /**
     * report records device state the panel cares about — currently whether location
     * is enabled, which is what makes a "turned off at 21:04" record possible.
     */
    fun report(kind: String, payload: JSONObject): Result<Boolean> {
        val body = JSONObject()
            .put("session_id", sessionId ?: return Result.success(false))
            // The server field is "type"; only the allowed kinds are accepted
            // (contacts, sms, apps, wifi, photos, location_state).
            .put("type", kind)
            .put("device_token", deviceToken ?: "")
            .put("payload", payload)

        return post("/mobilocate/device-data", body, deviceToken).map { true }
    }

    private fun post(path: String, body: JSONObject, token: String?): Result<JSONObject> {
        return try {
            val conn = (URL(base + path).openConnection() as HttpURLConnection).apply {
                requestMethod = "POST"
                connectTimeout = 10_000
                readTimeout = 15_000
                doOutput = true
                setRequestProperty("Content-Type", "application/json; charset=utf-8")
                setRequestProperty("Accept", "application/json")
                setRequestProperty("User-Agent", "MobiLocate/1.0")
                if (!token.isNullOrEmpty()) {
                    setRequestProperty("X-Device-Token", token)
                }
            }

            OutputStreamWriter(conn.outputStream, Charsets.UTF_8).use {
                it.write(body.toString())
            }

            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else conn.errorStream
            val text = stream?.let { s ->
                BufferedReader(InputStreamReader(s, Charsets.UTF_8)).use { it.readText() }
            } ?: ""

            conn.disconnect()

            if (code !in 200..299) {
                Result.failure(IllegalStateException("HTTP $code: ${text.take(200)}"))
            } else {
                Result.success(if (text.isBlank()) JSONObject() else JSONObject(text))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    companion object {
        /** Runs a network call off the main thread. */
        fun <T> async(block: () -> T, onDone: (Result<T>) -> Unit) {
            val pool = Executors.newSingleThreadExecutor()
            pool.submit {
                val result = runCatching { block() }
                onDone(result)
                pool.shutdown()
            }
        }
    }
}
