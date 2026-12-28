import java.io.FileInputStream
import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

// Kunci rilis di luar repo (EB-00): path berkas properti dari env CBT_KEYSTORE_PROPS.
// Tanpa berkas itu, build rilis gagal; APK tanpa tanda tangan rilis tidak boleh dibagikan.
val propsKunci = Properties()
val berkasKunci = System.getenv("CBT_KEYSTORE_PROPS")?.let { file(it) }
if (berkasKunci != null && berkasKunci.exists()) {
    FileInputStream(berkasKunci).use { propsKunci.load(it) }
}

fun prop(nama: String): String = providers.gradleProperty(nama).get()

android {
    namespace = "id.cbtgo.ujian"
    compileSdk = 36

    defaultConfig {
        applicationId = "id.cbtgo.ujian"
        minSdk = 24
        targetSdk = 36
        versionCode = prop("cbt.versiKode").toInt()
        versionName = prop("cbt.versiNama")
        resValue("string", "nama_aplikasi", prop("cbt.namaAplikasi"))
        buildConfigField("String", "SERVER_BAWAAN", "\"${prop("cbt.serverBawaan")}\"")
    }

    buildFeatures {
        buildConfig = true
        resValues = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    signingConfigs {
        create("rilis") {
            if (propsKunci.isNotEmpty()) {
                storeFile = file(propsKunci.getProperty("storeFile"))
                storePassword = propsKunci.getProperty("storePassword")
                keyAlias = propsKunci.getProperty("keyAlias")
                keyPassword = propsKunci.getProperty("keyPassword")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            if (propsKunci.isNotEmpty()) {
                signingConfig = signingConfigs.getByName("rilis")
            }
        }
    }

    lint {
        warningsAsErrors = false
        abortOnError = true
    }
}

dependencies {
    testImplementation("junit:junit:4.13.2")
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}
