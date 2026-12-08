"""Optional Linux-hosted arm64 debug APK for a configured EBE fork."""
import os
import re
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent.parent


def sdk_root():
    return Path(os.environ.get("ANDROID_HOME") or ROOT / ".tools/android-sdk")


def unavailable():
    if not (ROOT / "android/AndroidManifest.xml").is_file() or not (ROOT / "mobile").is_dir():
        return "configure the project's mobile binding and manifest (docs/android.md)"
    sdk = sdk_root()
    for path in ("build-tools/35.0.0/aapt2", "build-tools/35.0.0/d8", "build-tools/35.0.0/zipalign",
                 "build-tools/35.0.0/apksigner", "platforms/android-35/android.jar", "ndk/27.2.12479018/source.properties"):
        if not (sdk / path).is_file():
            return f"Android SDK missing {path}"
    for tool in ("ebitenmobile", "javac", "jar", "keytool", "java"):
        if not shutil.which(tool):
            return f"Android setup requires {tool} on PATH (docs/android.md)"
    jdk = Path(shutil.which("javac")).resolve().parent
    for name in ("java", "javac", "keytool", "jar"):
        if not (jdk/name).is_file():
            return f"Missing {name} in selected JDK: {jdk}"
    for name in ("java", "javac"):
        try:
            result = subprocess.run([jdk/name, "-version"], text=True, capture_output=True, timeout=10)
        except (OSError, subprocess.SubprocessError) as error:
            return str(error)
        pattern = r'(?:openjdk|java) version "21(?:[."]|$)' if name == "java" else r'javac 21(?:[.\s]|$)'
        if result.returncode or not re.search(pattern, result.stdout + result.stderr):
            return f"Use OpenJDK 21 for Android packaging ({jdk/name})"
    if not (ROOT / ".tools/android-debug.keystore").is_file():
        return "configure this project's development signing key (docs/android.md)"
    return ""


def package(output, env):
    sdk = sdk_root().resolve()
    platform = sdk / "platforms/android-35/android.jar"
    tools = sdk / "build-tools/35.0.0"
    env = dict(env, ANDROID_HOME=str(sdk), ANDROID_NDK_HOME=str(sdk/"ndk/27.2.12479018"))
    env["GOFLAGS"] = (env.get("GOFLAGS", "") + " -buildvcs=false").strip()
    jdk = Path(shutil.which("javac")).resolve().parent
    env.update(JAVA_HOME=str(jdk.parent), PATH=str(jdk) + os.pathsep + env["PATH"])

    def run(*args):
        subprocess.run(list(map(str, args)), cwd=ROOT, env=env, check=True, timeout=900)
    with tempfile.TemporaryDirectory(dir=ROOT/".tools") as tmp:
        work = Path(tmp)
        run("ebitenmobile", "bind", "-target", "android/arm64", "-androidapi", "23",
            "-javapkg", "org.ebe", "-o", work/"game.aar", "./mobile")
        with zipfile.ZipFile(work/"game.aar") as aar:
            aar.extractall(work/"aar")
        aar = work/"aar"
        classes, dex = work/"classes", work/"dex"
        classes.mkdir()
        dex.mkdir()
        run("javac", "-source", "8", "-target", "8", "-bootclasspath", platform, "-classpath",
            aar/"classes.jar", "-d", classes, *sorted((ROOT/"android").glob("*.java")))
        run("jar", "cf", work/"activity.jar", "-C", classes, ".")
        run(tools/"d8", "--lib", platform, "--min-api", "23", "--output", dex, aar/"classes.jar", work/"activity.jar")
        unsigned = work/"unsigned.apk"
        run(tools/"aapt2", "link", "-I", platform, "--manifest", ROOT/"android/AndroidManifest.xml", "-o", unsigned)
        with zipfile.ZipFile(unsigned, "a", compression=zipfile.ZIP_DEFLATED) as apk:
            for file in dex.glob("*.dex"):
                apk.write(file, file.name)
            for file in (aar/"jni").rglob("*.so"):
                apk.write(file, "lib/"+file.relative_to(aar/"jni").as_posix())
            for file in (aar/"assets").rglob("*"):
                if file.is_file():
                    apk.write(file, file.relative_to(aar).as_posix())
        run(tools/"zipalign", "-f", "-P", "16", "4", unsigned, work/"aligned.apk")
        signed = work/"signed.apk"
        run(tools/"apksigner", "sign", "--ks", ROOT/".tools/android-debug.keystore",
            "--ks-pass", "pass:android", "--out", signed, work/"aligned.apk")
        run(tools/"apksigner", "verify", "--verbose", signed)
        output.parent.mkdir(parents=True, exist_ok=True)
        # Stage beside the destination so replace is atomic across filesystems.
        with tempfile.TemporaryDirectory(dir=output.parent) as stage:
            candidate = Path(stage) / output.name
            shutil.copyfile(signed, candidate)
            candidate.replace(output)
