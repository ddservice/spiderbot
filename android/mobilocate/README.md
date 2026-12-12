# MobiLocate — Android client

The device side of MobiLocate. The server API already exists
(`/mobilocate/pair`, `/mobilocate/push`, `/mobilocate/device-data`); this is the app
that talks to it.

## What it does

- Pairs once with a 6-digit code from the panel and keeps the returned device token.
- Reports location on a foreground service, so Android does not kill it.
- Keeps a record of every time location was switched off, with a timestamp.
- Optionally restores location after it is switched off, when the phone has been
  prepared (see below).

## What it deliberately does not do

It does not read other apps' messages. That requires either an accessibility service
— which shows a permanent "this app can observe your screen" warning — or root. Both
are visible to the user and both break on OS updates, so they are not part of this
client.

## Building

Requires JDK 17 and the Android SDK (compileSdk 34, minSdk 26).

```bash
# from this directory
./gradlew assembleDebug
# APK at app/build/outputs/apk/debug/app-debug.apk
```

With only command-line tools installed:

```bash
sdkmanager "platforms;android-34" "build-tools;34.0.0"
./gradlew assembleDebug
```

## Preparing the phone

Two levels. The basic one needs nothing installed on a computer; the prepared one
makes the GPS restoration silent.

### Basic — no computer

1. Install the APK, allow installing from unknown sources.
2. Open the app, enter the pairing code from the panel.
3. Grant location: **Allow all the time** (not just "while using").
4. Disable battery optimisation for the app, or the service will be suspended.

Works everywhere. The limitation: when location is switched off, Android shows a
system prompt the user must accept to turn it back on.

### Prepared — one computer, once

Grants `WRITE_SECURE_SETTINGS`, which lets the service toggle location without a
prompt.

Over USB:

```bash
adb shell pm grant com.mobilocate.app android.permission.WRITE_SECURE_SETTINGS
adb shell dumpsys deviceidle whitelist +com.mobilocate.app
```

Over WiFi, without a cable (Android 11+; the phone shows the pairing values under
Developer options → Wireless debugging):

```bash
adb pair <phone-ip>:<pair-port>      # enter the 6-digit pairing code shown
adb connect <phone-ip>:<connect-port>
adb -s <phone-ip>:<connect-port> shell pm grant com.mobilocate.app android.permission.WRITE_SECURE_SETTINGS
```

Wireless debugging is the reason this client does not ship a `.bat` file: the grant is
one command, and on a modern phone it does not need a cable at all.

## Server contract

| Endpoint | Method | Body | Response |
|---|---|---|---|
| `/mobilocate/pair` | POST | `{"code":"123456","device_name":"...","device_model":"..."}` | `{"data":{"session_id":"...","device_token":"..."}}` |
| `/mobilocate/push` | POST | `{"session_id","device_token","latitude","longitude","accuracy","speed","altitude","provider","battery","timestamp"}` | `{"success":true}` |
| `/mobilocate/device-data` | POST | `{"session_id","device_token","kind":"...","payload":{...}}` | `{"success":true}` |

The token is sent in the body or as `X-Device-Token`.

## Layout

```
app/src/main/java/com/mobilocate/app/
  MainActivity.kt      pairing screen and status
  Api.kt               the three HTTP calls, no third-party dependencies
  LocationService.kt   foreground service, upload loop, GPS-off watchdog
  BootReceiver.kt      restarts the service after a reboot
  AdminReceiver.kt     device-admin hook (for the prepared path)
```
