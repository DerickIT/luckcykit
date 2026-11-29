#!/usr/bin/env python3
"""Publish signed beta/nightly desktop feeds to the R2 preview namespace.

Preview publication is intentionally separate from stable release publication:
only schema-3 manifests are accepted, objects are immutable under the channel
prefix, and the mutable feed is advanced with an ETag-guarded write.
"""

import argparse
import base64
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request

sys.path.insert(0, str(Path(__file__).parent))
_R2_MODULE_PATH = Path(__file__).with_name("publish-desktop-r2.py")
_R2_SPEC = importlib.util.spec_from_file_location("publish_desktop_r2", _R2_MODULE_PATH)
if _R2_SPEC is None or _R2_SPEC.loader is None:
    raise RuntimeError(f"Unable to load {_R2_MODULE_PATH}")
_R2_MODULE = importlib.util.module_from_spec(_R2_SPEC)
_R2_SPEC.loader.exec_module(_R2_MODULE)

IMMUTABLE = _R2_MODULE.IMMUTABLE
REVALIDATE = _R2_MODULE.REVALIDATE
S3 = _R2_MODULE.S3
PublishError = _R2_MODULE.PublishError
fingerprint = _R2_MODULE.fingerprint

PLATFORMS = {"darwin-arm64", "darwin-amd64", "windows-amd64", "linux-amd64"}
PUBLIC_BASE = "https://updates.luckyapi.com/luckytv"
PREVIEW_CHANNELS = {"beta", "nightly"}
MAX_MANIFEST = 2 * 1024 * 1024


def run(command):
    try:
        return subprocess.run(command, capture_output=True, text=True, timeout=600,
                              env={**os.environ, "AWS_PAGER": "", "AWS_EC2_METADATA_DISABLED": "true",
                                   "AWS_REQUEST_CHECKSUM_CALCULATION": "when_required",
                                   "AWS_RESPONSE_CHECKSUM_VALIDATION": "when_required"})
    except (OSError, subprocess.TimeoutExpired):
        raise PublishError("Required release command unavailable or timed out") from None


def parse_preview_version(channel, version):
    if channel == "beta":
        pattern = r"^v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)-beta\.[1-9][0-9]*$"
    elif channel == "nightly":
        pattern = r"^v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)-nightly\.[0-9]{8}\.[0-9]{4}\.[1-9][0-9]*\.[1-9][0-9]*\.[0-9a-fA-F]{7}$"
    else:
        raise PublishError(f"Unsupported preview channel: {channel}")
    if not re.fullmatch(pattern, version):
        raise PublishError(f"Invalid {channel} preview version: {version}")
    base = tuple(int(part) for part in re.match(r"^v(\d+)\.(\d+)\.(\d+)-", version).groups())
    suffix = version.split("-", 1)[1].split(".")
    if channel == "beta":
        return base + (0, 0, int(suffix[1]), 0, 0, "")
    return base + (int(suffix[1]), int(suffix[2]), 0, int(suffix[3]), int(suffix[4]), suffix[5].lower())


def compare_preview(channel, left, right):
    left_value = parse_preview_version(channel, left)
    right_value = parse_preview_version(channel, right)
    return (left_value > right_value) - (left_value < right_value)


def verify_manifest(path, verifier, channel):
    if path.stat().st_size > MAX_MANIFEST:
        raise PublishError("Manifest is too large")
    result = run([str(verifier), "verify", "--envelope", str(path), "--public-key-text", os.environ.get("LUCKYTV_UPDATER_PUBLIC_KEY", "")])
    if result.returncode:
        raise PublishError("Manifest signature or schema verification failed")
    try:
        envelope = json.loads(path.read_bytes())
        payload = json.loads(base64.b64decode(envelope["payload"], validate=True))
    except (ValueError, KeyError, TypeError, UnicodeError):
        raise PublishError("Manifest is not valid JSON") from None
    if payload.get("schema") != 3 or payload.get("channel") != channel:
        raise PublishError("Manifest must be schema 3 for the selected preview channel")
    version = payload.get("version")
    parse_preview_version(channel, version)
    if not isinstance(payload.get("platforms"), dict) or set(payload["platforms"]) != PLATFORMS:
        raise PublishError("Preview manifest must contain exactly all four desktop platforms")
    for platform, asset in payload["platforms"].items():
        name = f"LuckyTV-{version}-{platform}.zip"
        expected_prefix = f"{PUBLIC_BASE}/{channel}/{version}/"
        expected_url = expected_prefix + name
        urls = asset.get("urls")
        if asset.get("url") or urls != [expected_url] or asset.get("deltas"):
            raise PublishError(f"Preview asset URL contract failed for {platform}")
        if type(asset.get("size")) is not int or not 0 < asset["size"] <= 2 << 30:
            raise PublishError(f"Invalid preview archive size for {platform}")
        if not re.fullmatch(r"[a-f0-9]{64}", str(asset.get("sha256", ""))):
            raise PublishError(f"Invalid preview archive hash for {platform}")
    return payload


def public_check(url, expected_size, expected_hash):
    digest = hashlib.sha256()
    size = 0
    try:
        request = urllib.request.Request(url, headers={"Cache-Control": "no-cache", "User-Agent": "LuckyTV-Preview-Publisher"})
        with urllib.request.urlopen(request, timeout=60) as response:
            while chunk := response.read(1024 * 1024):
                size += len(chunk)
                if size > expected_size:
                    raise PublishError("Public preview object is larger than signed metadata")
                digest.update(chunk)
    except PublishError:
        raise
    except (OSError, ValueError, urllib.error.HTTPError):
        raise PublishError(f"Public preview readback failed: {url}") from None
    if size != expected_size or digest.hexdigest() != expected_hash:
        raise PublishError(f"Public preview size/hash mismatch: {url}")


def immutable_put(store, key, source):
    expected = fingerprint(source)
    with tempfile.TemporaryDirectory(prefix="luckytv-preview-check-") as directory:
        previous = Path(directory) / "object"
        etag = store.get(key, previous)
        if etag is None:
            store.put(key, source, IMMUTABLE)
            etag = store.get(key, previous)
        if etag is None or fingerprint(previous) != expected:
            raise PublishError(f"Immutable preview object already differs: {key}")


def stage(store, manifest, assets_dir, verifier, channel):
    payload = verify_manifest(manifest, verifier, channel)
    version = payload["version"]
    sources = []
    for platform, asset in payload["platforms"].items():
        name = f"LuckyTV-{version}-{platform}.zip"
        source = Path(assets_dir) / name
        if not source.is_file() or fingerprint(source) != (asset["size"], asset["sha256"]):
            raise PublishError(f"Local preview archive missing or differs: {name}")
        key = f"luckytv/{channel}/{version}/{name}"
        sources.append((key, source, asset))
    for key, source, asset in sources:
        immutable_put(store, key, source)
        public_check(asset["urls"][0], asset["size"], asset["sha256"])
    manifest_key = f"luckytv/{channel}/{version}/desktop-update.json"
    immutable_put(store, manifest_key, manifest)
    public_check(f"{PUBLIC_BASE}/{channel}/{version}/desktop-update.json", *fingerprint(manifest))
    return version


def activate(store, manifest, verifier, channel):
    payload = verify_manifest(manifest, verifier, channel)
    version = payload["version"]
    feed_key = f"luckytv/desktop-update-{channel}-v1.json"
    with tempfile.TemporaryDirectory(prefix="luckytv-preview-latest-") as directory:
        previous = Path(directory) / "previous.json"
        etag = store.get(feed_key, previous)
        if etag is not None:
            old = verify_manifest(previous, verifier, channel)
            comparison = compare_preview(channel, old["version"], version)
            if comparison > 0:
                raise PublishError("Refusing to move preview feed backwards")
            if comparison == 0:
                if fingerprint(previous) != fingerprint(manifest):
                    raise PublishError("Same preview version has different signed content")
                return version
            backup = f"luckytv/{channel}/feed-backups/{old['version']}-{fingerprint(previous)[1]}.json"
            immutable_put(store, backup, previous)
        if not store.put(feed_key, manifest, REVALIDATE, etag=etag):
            raise PublishError("Preview feed changed concurrently; verify and retry")
        current = Path(directory) / "current.json"
        if store.get(feed_key, current) is None or fingerprint(current) != fingerprint(manifest):
            raise PublishError("Preview feed readback mismatch")
        public_check(f"{PUBLIC_BASE}/desktop-update-{channel}-v1.json", *fingerprint(manifest))
    return version


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=["check-store", "stage", "activate"])
    parser.add_argument("--channel", choices=sorted(PREVIEW_CHANNELS), required=True)
    parser.add_argument("--manifest", type=Path)
    parser.add_argument("--assets-dir", type=Path)
    parser.add_argument("--verifier", type=Path)
    parser.add_argument("--endpoint-url", required=True)
    parser.add_argument("--bucket", default="luckytv-releases")
    args = parser.parse_args()
    try:
        store = S3(args.endpoint_url, args.bucket)
        if args.command == "check-store":
            store.check_conditions()
            return 0
        if args.manifest is None or args.verifier is None:
            raise PublishError("Preview publication requires --manifest and --verifier")
        if args.command == "stage":
            if args.assets_dir is None:
                raise PublishError("stage requires --assets-dir")
            stage(store, args.manifest, args.assets_dir, args.verifier, args.channel)
        else:
            activate(store, args.manifest, args.verifier, args.channel)
        return 0
    except PublishError as error:
        print(error, file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
