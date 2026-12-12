plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.mobilocate.app"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.mobilocate.app"
        minSdk = 26
        targetSdk = 34
        versionCode = 1
        versionName = "1.0.0"

        // Server address is a build-time constant: the APK talks to one deployment, and
        // a runtime setting would be one more thing the user could be talked into changing.
        buildConfigField("String", "BASE_URL", "\"https://id-verifyth.com\"")
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }

    buildFeatures { buildConfig = true }
}

// No third-party runtime dependencies on purpose: the HTTP layer uses
// HttpURLConnection and org.json from the platform, so the APK has nothing to keep
// up to date and no library can break the build.
dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
}