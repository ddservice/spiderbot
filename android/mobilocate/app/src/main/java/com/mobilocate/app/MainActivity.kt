package com.mobilocate.app

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.PowerManager
import android.provider.Settings
import android.text.InputType
import android.view.Gravity
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat

/**
 * One screen: the pairing code, and the state of the service.
 *
 * The layout is built in code rather than XML because it is a handful of views and a
 * single screen; a layout file would be more to keep in sync than it saves.
 */
class MainActivity : AppCompatActivity() {

    private lateinit var api: Api
    private lateinit var codeInput: EditText
    private lateinit var status: TextView
    private lateinit var action: Button

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        api = Api(BuildConfig.BASE_URL)
        setContentView(buildLayout())
        refresh()
        requestPermissionsIfNeeded()
    }

    private fun buildLayout(): ScrollView {
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(24), dp(32), dp(24), dp(24))
        }

        root.addView(TextView(this).apply {
            text = "MobiLocate"
            textSize = 24f
            gravity = Gravity.CENTER_HORIZONTAL
        })

        root.addView(TextView(this).apply {
            text = "รายงานตำแหน่งไปยังแผงควบคุม"
            textSize = 13f
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(0, dp(6), 0, dp(28))
        })

        status = TextView(this).apply {
            textSize = 14f
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(0, 0, 0, dp(20))
        }
        root.addView(status)

        codeInput = EditText(this).apply {
            hint = "รหัสเชื่อมต่อ 6 หลัก"
            inputType = InputType.TYPE_CLASS_NUMBER
            textSize = 20f
            gravity = Gravity.CENTER
        }
        root.addView(codeInput, LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        ).apply { bottomMargin = dp(16) })

        action = Button(this).apply {
            text = "เชื่อมต่อ"
            setOnClickListener { onAction() }
        }
        root.addView(action, LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        ).apply { bottomMargin = dp(12) })

        root.addView(Button(this).apply {
            text = "เปิดสิทธิ์ที่จำเป็น"
            setOnClickListener { openSettings() }
        }, LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        ))

        return ScrollView(this).apply { addView(root) }
    }

    /** One button: pair when unpaired, stop when running. */
    private fun onAction() {
        if (api.isPaired) {
            LocationService.stop(this)
            api.forget()
            refresh()
            return
        }

        val code = codeInput.text.toString().trim()
        if (code.length != 6) {
            status.text = "กรอกรหัสให้ครบ 6 หลัก"
            return
        }

        status.text = "กำลังเชื่อมต่อ…"
        action.isEnabled = false

        Api.async(
            {
                api.pair(code, deviceName(), deviceModel()).getOrThrow()
            },
            { result ->
                action.isEnabled = true
                result.fold(
                    onSuccess = {
                        codeInput.setText("")
                        LocationService.start(this)
                        refresh()
                    },
                    onFailure = { status.text = "เชื่อมต่อไม่สำเร็จ: ${it.message?.take(80)}" }
                )
            }
        )
    }

    private fun refresh() {
        if (api.isPaired) {
            status.text = "เชื่อมต่อแล้ว\nเซสชัน ${api.sessionId?.take(8)}…\n" +
                if (LocationService.SETTINGS_WRITABLE) {
                    "เตรียมเครื่องแล้ว — กู้ GPS อัตโนมัติได้"
                } else {
                    "ยังไม่เตรียมเครื่อง — กู้ GPS ต้องกดยืนยัน"
                }
            action.text = "หยุดและยกเลิกการเชื่อมต่อ"
            codeInput.isEnabled = false
        } else {
            status.text = "ยังไม่ได้เชื่อมต่อ"
            action.text = "เชื่อมต่อ"
            codeInput.isEnabled = true
        }
    }

    /** Asks for the permissions the service needs, in the order Android requires. */
    private fun requestPermissionsIfNeeded() {
        val wanted = mutableListOf(
            Manifest.permission.ACCESS_FINE_LOCATION,
            Manifest.permission.ACCESS_COARSE_LOCATION
        )
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            wanted.add(Manifest.permission.POST_NOTIFICATIONS)
        }
        // Background location must be requested on its own, after foreground location
        // has been granted; asking for both together is ignored.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q &&
            ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_FINE_LOCATION)
            == PackageManager.PERMISSION_GRANTED
        ) {
            wanted.add(Manifest.permission.ACCESS_BACKGROUND_LOCATION)
        }

        val missing = wanted.filter {
            ContextCompat.checkSelfPermission(this, it) != PackageManager.PERMISSION_GRANTED
        }
        if (missing.isNotEmpty()) {
            ActivityCompat.requestPermissions(this, missing.toTypedArray(), 1001)
        }
    }

    private fun openSettings() {
        // Battery optimisation is the single most common reason a service stops.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            val pm = getSystemService(POWER_SERVICE) as PowerManager
            if (!pm.isIgnoringBatteryOptimizations(packageName)) {
                runCatching {
                    startActivity(Intent(
                        Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS,
                        Uri.parse("package:$packageName")
                    ))
                }
            }
        }
        runCatching {
            startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                Uri.parse("package:$packageName")))
        }
    }

    private fun deviceName(): String =
        "${Build.MANUFACTURER} ${Build.MODEL}".trim()

    private fun deviceModel(): String = Build.MODEL ?: "unknown"

    private fun dp(v: Int): Int = (v * resources.displayMetrics.density).toInt()

    companion object {
        private const val POWER_SERVICE = android.content.Context.POWER_SERVICE
    }
}
