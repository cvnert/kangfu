"""CLI for real-device testing without running the web console."""
import argparse
import json
from pathlib import Path

from transport import BoardConnection


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", default="COM3")
    group = parser.add_mutually_exclusive_group()
    group.add_argument("--text")
    group.add_argument("--file", type=Path)
    group.add_argument("--page", type=int, help="one-based page number")
    group.add_argument("--capture", type=Path, help="save raw 480x480 RGB565_LE framebuffer")
    group.add_argument("--clear", action="store_true")
    args = parser.parse_args()
    board = BoardConnection.connect(args.port)
    try:
        if args.file or args.text:
            text = args.file.read_text(encoding="utf-8-sig") if args.file else args.text
            result = board.command("display", text=text)
        elif args.page is not None:
            result = board.command("page", page=args.page - 1)
        elif args.clear:
            result = board.command("clear")
        elif args.capture:
            data = board.command("capture")
            args.capture.write_bytes(data)
            result = {"saved": str(args.capture), "bytes": len(data)}
        else:
            result = board.command("ping")
        print(json.dumps(result, ensure_ascii=False, indent=2))
    finally:
        board.close()


if __name__ == "__main__":
    main()
