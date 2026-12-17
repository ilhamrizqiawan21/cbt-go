# Lingkungan build APK (EB-00, G-123). Pakai: source scripts/android-env.sh
# Toolchain dipinjam dari siata-mobile (JDK 17, Android SDK 34-36, cache Gradle 9.5/AGP 9.3.1);
# ganti lokasinya dengan CBT_ANDROID_TOOLING bila toolchain dipindah.
CBT_ANDROID_TOOLING="${CBT_ANDROID_TOOLING:-$HOME/Projects/siata-mobile/.tooling}"
if [ ! -x "$CBT_ANDROID_TOOLING/jdk/bin/java" ] || [ ! -d "$CBT_ANDROID_TOOLING/android-sdk/platforms" ]; then
	echo "android-env: toolchain tidak ditemukan di $CBT_ANDROID_TOOLING" >&2
	return 1 2>/dev/null || exit 1
fi
export JAVA_HOME="$CBT_ANDROID_TOOLING/jdk"
export ANDROID_HOME="$CBT_ANDROID_TOOLING/android-sdk"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export GRADLE_USER_HOME="$CBT_ANDROID_TOOLING/gradle"
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/build-tools/36.0.0:$PATH"
# Kunci tanda tangan rilis disimpan di luar repo; hilang = APK terpasang tidak bisa diperbarui.
export CBT_KEYSTORE_PROPS="${CBT_KEYSTORE_PROPS:-$HOME/.config/cbt-go/rilis.properties}"
