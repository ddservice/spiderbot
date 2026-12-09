# MobiLocate (Android agent)

Device agent for Spider-BOT v5. Pairs with a session using an 8-character code
and pushes GPS positions to the collector every 15 seconds.

## Flow

```
Admin / LIFF                              Phone (this app)
──────────────────────────────────────    ─────────────────────────────
POST /api/mobilocate/sessions             
   -> session_id                          
POST /api/mobilocate/sessions/:id/        
     pairing-code                         
   -> code (8 chars, TTL 10 min)  ──────▶ user types URL + code
                                          POST /mobilocate/pair  {code}
                                   ◀────── {session_id, device_token}
                                          foreground service every 15 s
                                          POST /mobilocate/push
                                          {session_id, device_token, lat, lng, ...}
                                   ◀────── 200 {"success":true}
GET /api/mobilocate/sessions/:id/position -> latest fix
```

## Build

Requires Android SDK 34 + JDK 17.

```bash
cd mobile/mobilocate
# local.properties (or ANDROID_HOME) must point at your SDK
echo "sdk.dir=C:\\\\Android\\\\Sdk" > local.properties
./gradlew :app:assembleDebug        # Windows: gradlew.bat
# output: app/build/outputs/apk/debug/app-debug.apk
```

The Gradle wrapper is **not** committed (no network access was available to
generate `gradle-wrapper.jar`). Generate it once with:

```bash
gradle wrapper --gradle-version 8.7
```

or open the folder in Android Studio, which will provision it automatically.

## Permissions the operator must grant on the device

1. Location → **Allow all the time** (background tracking).
2. Battery → **Unrestricted** (button in the app opens the system screen).
3. Notifications → allow (foreground service notice must stay visible).
4. On Xiaomi/Oppo/Vivo also enable **Autostart** in the vendor settings.

## Server endpoints used

| Method | Path | Auth |
|--------|------|------|
| POST | `/api/mobilocate/sessions` | admin JWT |
| POST | `/api/mobilocate/sessions/:id/pairing-code` | admin JWT |
| POST | `/mobilocate/pair` | pairing code |
| POST | `/mobilocate/push` | device token |
| POST | `/mobilocate/device-data` | device token |
| GET | `/api/mobilocate/sessions/:id/device-data` | admin JWT |

## Device data snapshots (B3)

The agent uploads four snapshot types on demand ("อัปเดตข้อมูลเครื่อง" button)
and then every 10 minutes while tracking:

| type | source | permission |
|------|--------|-----------|
| `contacts` | `ContactsContract.Phone` (name + number, max 500) | `READ_CONTACTS` |
| `sms` | `Telephony.Sms.Inbox` (last 200) | `READ_SMS` |
| `apps` | `PackageManager.getInstalledPackages` | none |
| `wifi` | `WifiManager.connectionInfo` (SSID/BSSID/RSSI) | — |

Payload is a JSON array; the server stores it in `mobilocate_device_data` and
updates the matching counter column on `mobilocate_sessions`
(`contacts_count`, `sms_count`, `apps_installed`, `wifi_networks`).

Missing permissions produce an empty array — an upload never throws, so a
denied permission cannot block location tracking.


A pairing code is single-use and expires after 10 minutes. The device token
issued at pairing time is what authorises every later check-in, so the admin
session can be closed without stopping tracking.
