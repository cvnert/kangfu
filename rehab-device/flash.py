"""Write app0 only, after verifying a full original flash backup exists."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "artifacts/board-tools"))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", default="COM3")
    parser.add_argument("--restore", action="store_true", help="restore the backed-up original app0")
    args = parser.parse_args()
    folder = ROOT / "artifacts/device-backups"
    manifest = json.loads((folder / "backup-manifest.json").read_text(encoding="utf-8"))
    original = (folder / "waveshare-2.16-before-20261127.bin").read_bytes()
    if len(original) != 16777216 or hashlib.sha256(original).hexdigest() != manifest["sha256"]:
        raise SystemExit("Original full backup is missing or checksum is invalid; nothing written")
    if original[0x10000] != 0xE9 or original[0x8000:0x8002] != b"\xaa\x50":
        raise SystemExit("Backup does not contain the expected app0 and partition table")
    if args.restore:
        image = folder / "original-app0.bin"
        image.write_bytes(original[0x10000:0x150000])
    else:
        image = ROOT / "artifacts/device-build/ReplyDisplay.ino.bin"
    size = image.stat().st_size
    if size <= 0 or size > 0x140000:
        raise SystemExit("Image does not fit the existing app0 partition; nothing written")
    print(json.dumps({"operation": "restore" if args.restore else "flash", "address": "0x10000",
                      "bytes": size, "sha256": hashlib.sha256(image.read_bytes()).hexdigest()}), flush=True)
    import esptool
    esptool.main(["--chip", "esp32s3", "--port", args.port, "--baud", "460800", "--no-stub",
                  "write-flash", "--no-compress", "0x10000", str(image)])


if __name__ == "__main__":
    main()
