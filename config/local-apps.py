"""Sign pinned mise releases locally. Run with the Python managed by mise."""
import ctypes
import hashlib
import os
from pathlib import Path
import plistlib
import re
import secrets
import subprocess as sp
import sys
import tempfile
import tomllib

HOME = Path.home()
CONFIG = Path(__file__).parent
KEY = HOME / ".local/state/local-apps/signing.sha1"
MISE = HOME / ".local/bin/mise"
APPS = Path("/Applications")
IDS = {
    "rayvy": "dev.rayvy.Rayvy",
    "remap": "com.local.remap",
    "pulse": "com.mkamono.Pulse",
    "menu-bar-shelf": "local.macos.MenuBarShelf.Standalone",
}
os.environ["PATH"] = "/usr/bin:/bin:/usr/sbin:/sbin"


def run(*cmd, **kwargs):
    sp.run(cmd, check=True, **kwargs)


def identity():
    # Self-signed leaf only. No trust root or machine-wide trust changes.
    chain = HOME / "Library/Keychains/login.keychain-db"
    name = "Local App Signing"

    if KEY.exists():
        fingerprint = KEY.read_text().strip()
        if not re.fullmatch(r"[A-F0-9]{40}", fingerprint):
            sys.exit(f"Invalid signing fingerprint: {KEY}")
        return fingerprint

    KEY.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as folder:
        tmp = Path(folder)
        conf = tmp / "openssl.cnf"
        conf.write_text(f"""[req]
prompt=no
distinguished_name=dn
x509_extensions=sign
[dn]
CN={name}
[sign]
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=critical,codeSigning
subjectKeyIdentifier=hash
""")
        password = secrets.token_hex(32)
        run("openssl", "req", "-new", "-x509", "-config", conf, "-newkey", "rsa:3072",
            "-nodes", "-sha256", "-days", "3650", "-keyout", tmp/"key", "-out", tmp/"cert")
        run("openssl", "pkcs12", "-export", "-inkey", tmp/"key", "-in", tmp/"cert",
            "-name", name, "-out", tmp/"id.p12", "-passout", "env:P12", env=dict(os.environ, P12=password))
        cert = sp.check_output(["openssl", "x509", "-in", tmp/"cert", "-outform", "DER"])
        # codesign selects an identity by its SHA-1 certificate fingerprint.
        fingerprint = hashlib.sha1(cert).hexdigest().upper()
        run("security", "import", tmp/"id.p12", "-k", chain, "-x", "-P", password, "-T", "/usr/bin/codesign")
        KEY.write_text(fingerprint + "\n")
        return fingerprint


def packages():
    with (CONFIG / "config.macos.toml").open("rb") as stream:
        entries = tomllib.load(stream)["bootstrap"]["packages"]
    return {name: entries[f"macos-app:{name}"] for name in IDS}


def verified_release(name, package, tmp):
    version = package["version"]
    digest = package["sha256"]
    url = package["url"].replace("{{version}}", version)
    if not re.fullmatch(r"[0-9a-f]{64}", digest) or not url.startswith(f"https://github.com/Mkamono/{name}/releases/download/v{version}/"):
        sys.exit(f"{name}: unexpected release URL")
    archive = tmp / "release.zip"
    cache = HOME / "Library/Caches/mise/system-brew/casks"
    for candidate in cache.glob(f"{name}-{version}-*.zip"):
        data = candidate.read_bytes()
        if hashlib.sha256(data).hexdigest() == digest:
            archive.write_bytes(data)
            break
    else:
        run("curl", "-fsSL", "--proto", "=https", "--retry", "2", url, "-o", archive)
    if hashlib.sha256(archive.read_bytes()).hexdigest() != digest:
        sys.exit(f"{name}: SHA-256 mismatch")
    run("ditto", "-xk", archive, tmp)
    return tmp / package["artifact"]


def check_bundle(name, path):
    if path.is_symlink() or any(p.is_symlink() for p in path.rglob("*")):
        sys.exit(f"{name}: unexpected symlink")
    info = plistlib.loads((path/"Contents/Info.plist").read_bytes())
    if info["CFBundleIdentifier"] != IDS[name]:
        sys.exit(f"{name}: unexpected bundle ID")
    return info


def sign(name, path, key):
    check_bundle(name, path)
    run("codesign", "-fs", key, "--timestamp=none", path)
    run("codesign", "--verify", "--strict", "-R=" + requirement(name, key), path)


def requirement(name, key):
    return f'identifier "{IDS[name]}" and certificate leaf = H"{key}"'


def apply(name, package, key):
    artifact = package["artifact"]
    if Path(artifact).name != artifact or not artifact.endswith(".app"):
        sys.exit(f"{name}: invalid app filename")
    app = APPS / artifact
    info = check_bundle(name, app)
    if sp.run(["codesign", "--verify", "--strict", "-R=" + requirement(name, key), app],
              stderr=sp.DEVNULL).returncode == 0:
        print(name, "already signed")
        return
    # Stage on the same volume and replace the entire bundle atomically.
    with tempfile.TemporaryDirectory(dir=APPS, prefix=".mise-sign-") as folder:
        staged = verified_release(name, package, Path(folder))
        run("diff", "-qr", staged, app)
        sign(name, staged, key)
        swap = ctypes.CDLL(None, use_errno=True).renamex_np
        if swap(os.fsencode(staged), os.fsencode(app), 2):  # RENAME_SWAP
            raise OSError(ctypes.get_errno(), "renamex_np")
    restart_if_running(name, app, info["CFBundleExecutable"])
    print(name, "signed")


def restart_if_running(name, app, executable):
    exe = app / "Contents/MacOS" / executable
    match = sp.run(["pgrep", "-fx", re.escape(str(exe)) + "( .*)?"], capture_output=True, text=True)
    pids = match.stdout.split()
    if not pids:
        return
    job = f"gui/{os.getuid()}/dev.mise.{name}"
    agent = sp.run(["launchctl", "print", job], capture_output=True, text=True)
    # A registered but idle agent can coexist with a manually opened instance.
    managed = re.search(r"^\s*pid = (\d+)$", agent.stdout, re.M)
    for pid in pids:
        if not managed or pid != managed[1]:
            try:
                os.kill(int(pid), 15)
            except ProcessLookupError:
                pass
    if agent.returncode == 0:
        run("launchctl", "kickstart", "-k", job)
    else:
        run("open", "-n", app)


def main(mode, *args):
    if mode == "build" and len(args) == 2 and args[0] in IDS:
        sign(args[0], Path(args[1]).resolve(), identity())
        return
    if mode == "update" and len(args) == 1 and args[0] in IDS:
        names = args
    elif mode in ("update-all", "post-packages") and not args:
        names = list(IDS)
    else:
        sys.exit("Use app:update <rayvy|remap|pulse|menu-bar-shelf>, app:update-all or app:sign <name> <path>")
    pinned = packages()
    if mode != "post-packages":
        run(MISE, "bootstrap", "packages", "apply", *["macos-app:" + n for n in names], cwd=HOME)
    key = identity()
    for name in names:
        apply(name, pinned[name], key)


if __name__ == "__main__":
    main(*sys.argv[1:])
