# https://github.com/SenzdettaCore/gml

from __future__ import annotations
from dataclasses import dataclass
from pathlib import Path
import os
import re
import sys
import urllib.error
import urllib.request

@dataclass
class LicenseEntry:
    name: str
    download_url: str

LICENSE_HEADER_RE = re.compile(r"^\[License:\s*(.+?)\s*\]$")
KEY_VALUE_RE = re.compile(r"^([a-zA-Z0-9_-]+)\s*:\s*(.+?)\s*$")

def strip_comment(line: str) -> str:
    quote_char: str | None = None
    escaped = False
    result: list[str] = []

    for ch in line:
        if escaped:
            result.append(ch)
            escaped = False
            continue

        if ch == "\\":
            result.append(ch)
            escaped = True
            continue

        if quote_char is None:
            if ch in ("'", '"'):
                quote_char = ch
                result.append(ch)
            elif ch == "#":
                break
            else:
                result.append(ch)
        else:
            if ch == quote_char:
                quote_char = None
            result.append(ch)

    return "".join(result).strip()

def unwrap_value(raw: str) -> str:
    val = raw.strip()
    if len(val) >= 2 and val[0] in ("'", '"') and val[-1] == val[0]:
        quote_char = val[0]
        inner = val[1:-1]
        if quote_char == '"':
            return inner.replace('\\"', '"').replace("\\\\", "\\")
        return inner.replace("\\'", "'").replace("\\\\", "\\")
    return val

def get_root_project() -> Path:
    root_env = os.environ.get("__root_project__")
    if not root_env:
        raise EnvironmentError(
            "Environment variable __root_project__ is not set",
        )
    return Path(root_env).expanduser().resolve()

__root_project__ = get_root_project()
conf_file = __root_project__ / "imod" / "data" / "license.gmlconf"
output_dir = __root_project__ / "imod" / "license"

def parse_license_gmlconf(conf_path: Path) -> list[LicenseEntry]:
    if not conf_path.is_file():
        raise FileNotFoundError(
            f"file {str(conf_path).removeprefix(f"{__root_project__}/")} not found",
        )

    entries: list[LicenseEntry] = []
    current_name: str | None = None
    current_url: str | None = None

    def flush_current() -> None:
        if current_name and current_url:
            entries.append(
                LicenseEntry(
                    name=current_name,
                    download_url=current_url,
                ),
            )

    with conf_path.open("r", encoding="utf-8") as f:
        for raw_line in f:
            line = strip_comment(raw_line)
            if not line:
                continue

            header_match = LICENSE_HEADER_RE.match(line)
            if header_match:
                flush_current()
                current_name = unwrap_value(
                    header_match.group(1),
                ).strip()
                current_url = None
                continue

            kv_match = KEY_VALUE_RE.match(line)
            if kv_match and current_name is not None:
                key = kv_match.group(1)
                val = unwrap_value(kv_match.group(2)).strip()
                if key == "download":
                    current_url = val

    flush_current()
    return entries

def download_raw_bytes(url: str, timeout: int = 30) -> bytes:
    req = urllib.request.Request(
        url,
        headers={
            "User-Agent":
            "Mozilla/5.0",
        },
    )

    with urllib.request.urlopen(req, timeout=timeout) as resp:
        status = getattr(resp, "status", 200)
        if status != 200:
            raise RuntimeError(
                f"HTTP status {status}",
            )

        data = resp.read()
        if not data:
            raise ValueError(
                f"Download content is empty",
            )

        return data

def safe_write_bytes(target_path: Path, data: bytes) -> None:
    target_path.parent.mkdir(
        parents=True,
        exist_ok=True,
    )

    temp_path = target_path.with_name(
        f".{target_path.name}.tmp.{os.getpid()}",
    )

    try:
        with temp_path.open("wb") as out:
            out.write(data)
            out.flush()
            os.fsync(out.fileno())
        os.replace(temp_path, target_path)
    except Exception:
        if temp_path.exists():
            try:
                temp_path.unlink()
            except OSError:
                pass
        raise

def main() -> int:
    try:
        entries = parse_license_gmlconf(conf_file)
    except Exception as exc:
        print(
            f"\x1b[1;31m[!] \x1b[0mFailed to parse: \x1b[0;32m{str(conf_file).removeprefix(f"{__root_project__}/")} \x1b[1;90m(\x1b[0;36m{exc}\x1b[1;90m)\x1b[0m",
            file=sys.stderr,
        )
        return 1

    ok_count = 0
    fail_count = 0

    print(f"\x1b[?25l", end="")
    for entry in entries:
        out_file = output_dir / f"{entry.name}.txt"
        try:
            raw_bytes = download_raw_bytes(entry.download_url)
            safe_write_bytes(out_file, raw_bytes)
            print(
                f"\r\x1b[0;32m[+] \x1b[0mUpdate: \x1b[0;32m{entry.name} \x1b[1;90m-> \x1b[0;32m{str(out_file).removeprefix(f"{__root_project__}/")}\x1b[0m\x1b[K",
                end="",
            )
            ok_count += 1
        except (
            urllib.error.URLError,
            TimeoutError,
            RuntimeError,
            ValueError,
            OSError,
        ) as exc:
            print(
                f"\r\x1b[1;31m[!] \x1b[0mFail to download: \x1b[0;32m{entry.name} \x1b[1;90m(\x1b[0;37murl: \x1b[0;36m{entry.download_url}\x1b[1;90m, \x1b[0;37mexit: \x1b[0;36m{exc}\x1b[1;90m)\x1b[0m\x1b[K",
                end="",
                file=sys.stderr,
            )
            fail_count += 1

    print(f"\x1b[?25h", end="")
    print()
    print(
        f"\x1b[1;34m[+] \x1b[0mInfo: \x1b[0;32m{ok_count} ok\x1b[1;90m, \x1b[0;32m{fail_count} fail\x1b[0m",
    )
    return 1 if fail_count > 0 and ok_count == 0 else 0

if __name__ == "__main__":
    raise SystemExit(main())

# Copyright (c) 2026 Senzdetta