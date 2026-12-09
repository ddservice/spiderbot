package com.spiderbot.mobilocate

import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.net.HttpURLConnection
import java.net.URL

/** Result of a JSON POST. */
data class ApiResult(val ok: Boolean, val code: Int, val body: JSONObject)

/**
 * Minimal JSON-over-HTTP client. Framework only, so the APK stays tiny and
 * needs no dependency resolution.
 */
object Api {
    private const val TIMEOUT_MS = 15_000

    fun postJson(url: String, payload: JSONObject): ApiResult {
        var conn: HttpURLConnection? = null
        return try {
            conn = (URL(url).openConnection() as HttpURLConnection).apply {
                requestMethod = "POST"
                connectTimeout = TIMEOUT_MS
                readTimeout = TIMEOUT_MS
                doOutput = true
                setRequestProperty("Content-Type", "application/json; charset=utf-8")
                setRequestProperty("Accept", "application/json")
            }
            OutputStreamWriter(conn.outputStream, Charsets.UTF_8).use { it.write(payload.toString()) }

            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else conn.errorStream
            val text = stream?.let {
                BufferedReader(InputStreamReader(it, Charsets.UTF_8)).use { r -> r.readText() }
            } ?: ""
            val json = if (text.isBlank()) JSONObject() else JSONObject(text)
            ApiResult(code in 200..299, code, json)
        } catch (e: Exception) {
            ApiResult(false, -1, JSONObject().put("error", e.message ?: "network error"))
        } finally {
            conn?.disconnect()
        }
    }
}
