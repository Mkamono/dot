"""Apply a small, public subset of Vivaldi preferences while it is stopped."""
import json
import os
import tempfile
import tomllib
import uuid
from pathlib import Path
from urllib.parse import urlsplit

BASE = Path(__file__).resolve().parent
ROOT = Path.home() / "Library/Application Support/Vivaldi"


def add_shortcuts(v, spec):
    # Vivaldi stores the complete command map once any shortcut is customized.
    if not v.get("actions"):
        frameworks = Path("/Applications/Vivaldi.app/Contents/Frameworks")
        schema = next(frameworks.glob("*/Versions/Current/Resources/vivaldi/prefs_definitions.json"))
        v["actions"] = json.loads(schema.read_bytes())["vivaldi"]["actions"]["default_mac"]
    commands = v["actions"][0]
    for index, key in spec["workspace_shortcuts"].items():
        name = f"COMMAND_WORKSPACE_SWITCH_{index}"
        for other, command in commands.items():
            if other != name and key in command.get("shortcuts", []):
                raise ValueError(f"{key} is already assigned to {other}")
        keys = commands[name].setdefault("shortcuts", [])
        if key not in keys:
            keys.append(key)


def merge(data, spec):
    v = data.setdefault("vivaldi", {})
    add_shortcuts(v, spec)
    for key, value in spec["preferences"].items():
        target = v
        *parents, leaf = key.split(".")
        for part in parents:
            target = target.setdefault(part, {})
        target[leaf] = value
    v.setdefault("appearance", {})["css_ui_mods_directory"] = str(BASE / "css")
    ws = v["workspaces"]
    managed, routes = {}, []
    for entry in spec["workspace"]:
        ident = entry["id"]
        if ident in managed:
            raise ValueError("Duplicate workspace ID")
        managed[ident] = {k: entry[k] for k in ("id", "name", "emoji")}
        for prefix in entry["prefixes"]:
            url = urlsplit(prefix)
            if url.scheme != "https" or not url.hostname or url.username or not url.path.startswith("/"):
                raise ValueError(f"Expected an HTTPS prefix including / after hostname: {prefix}")
            if any(prefix.startswith(r["expression"]) for r in routes):
                raise ValueError(f"An earlier route already matches {prefix}")
            routes.append(dict(id=str(uuid.uuid5(uuid.NAMESPACE_URL, prefix)),
                               type="STARTSWITH", expression=prefix, workspaceId=ident))
    # Preserve user-created spaces and rules. Never remove a space containing tabs.
    existing = {w["id"]: w for w in ws.get("list", [])}
    ws["list"] = [existing.pop(i, {}) | w for i, w in managed.items()] + list(existing.values())
    ws["link_routes"] = routes + [r for r in ws.get("link_routes", [])
        if r.get("id") != str(uuid.uuid5(uuid.NAMESPACE_URL, r.get("expression", "")))]
    return data


def apply(root):
    lock = root / "SingletonLock"
    path = root / "Default/Preferences"
    if lock.is_symlink() or lock.exists():
        raise SystemExit("Vivaldi を ⌘Q で終了してから再実行してください。")
    spec = tomllib.loads((BASE / "config.toml").read_text())
    old = path.read_bytes() if path.exists() else None
    result = merge(json.loads(old or b"{}"), spec)
    if old and result == json.loads(old):
        print("Vivaldi 設定は適用済みです。")
        return
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as f:
        tmp = Path(f.name)
        f.write(json.dumps(result, ensure_ascii=False, separators=(",", ":")).encode())
    try:
        if lock.is_symlink() or lock.exists() or (path.read_bytes() if path.exists() else None) != old:
            raise SystemExit("Vivaldi の状態が変わったため中止しました。")
        os.replace(tmp, path)
    finally:
        tmp.unlink(missing_ok=True)
    print("Vivaldi 設定を適用しました。")


if __name__ == "__main__":
    apply(ROOT)
