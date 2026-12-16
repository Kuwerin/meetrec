"""Extract named OBS audio tracks to 16 kHz mono WAV. Does not copy the source."""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
RECORDING_PATH_FILE = ROOT / "testdata" / "recording.path"
FIXTURES = ROOT / "poc" / "fixtures"
WANTED = ("Microphone", "Desktop")


def recording_path() -> Path:
    raw = RECORDING_PATH_FILE.read_text(encoding="utf-8").strip()
    path = Path(raw).expanduser()
    if not path.is_file():
        raise SystemExit(f"recording not found: {path}")
    return path


def probe(path: Path) -> list[dict]:
    result = subprocess.run(
        [
            "ffprobe",
            "-hide_banner",
            "-loglevel",
            "error",
            "-show_streams",
            "-show_entries",
            "stream=index,codec_type,codec_name,channels,sample_rate,duration,start_time:stream_tags=name",
            "-of",
            "json",
            str(path),
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return json.loads(result.stdout)["streams"]


def audio_tracks(streams: list[dict]) -> dict[str, dict]:
    found: dict[str, dict] = {}
    audio_index = 0
    for stream in streams:
        if stream.get("codec_type") != "audio":
            continue
        name = (stream.get("tags") or {}).get("name")
        if name:
            found[name] = {
                "name": name,
                "stream_index": stream["index"],
                "audio_index": audio_index,
                "codec_name": stream.get("codec_name"),
                "channels": stream.get("channels"),
                "sample_rate": stream.get("sample_rate"),
                "duration": stream.get("duration"),
                "start_time": stream.get("start_time"),
            }
        audio_index += 1
    return found


def extract(source: Path, stream_index: int, dest: Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        [
            "ffmpeg",
            "-y",
            "-hide_banner",
            "-loglevel",
            "error",
            "-i",
            str(source),
            "-map",
            f"0:{stream_index}",
            "-vn",
            "-ac",
            "1",
            "-ar",
            "16000",
            "-c:a",
            "pcm_s16le",
            str(dest),
        ],
        check=True,
    )


def parse_args(argv: list[str]) -> tuple[Path | None, Path]:
    source: Path | None = None
    fixtures = FIXTURES
    index = 0
    while index < len(argv):
        arg = argv[index]
        if arg == "--source" and index + 1 < len(argv):
            source = Path(argv[index + 1]).expanduser()
            index += 2
            continue
        if arg == "--fixtures" and index + 1 < len(argv):
            fixtures = Path(argv[index + 1]).expanduser()
            index += 2
            continue
        raise SystemExit(f"unknown argument: {arg}")
    return source, fixtures


def main(argv: list[str] | None = None) -> None:
    source_arg, fixtures = parse_args(list(argv or []))
    source = source_arg if source_arg is not None else recording_path()
    if not source.is_file():
        raise SystemExit(f"recording not found: {source}")
    tracks = audio_tracks(probe(source))
    missing = [name for name in WANTED if name not in tracks]
    if missing:
        names = ", ".join(sorted(tracks)) or "(none)"
        raise SystemExit(f"missing tracks {missing}; found {names}")

    written = {}
    for name in WANTED:
        dest = fixtures / f"{name.lower()}.wav"
        extract(source, tracks[name]["stream_index"], dest)
        tracks[name]["wav"] = str(dest)
        written[name] = tracks[name]

    manifest = {
        "source": str(source),
        "source_copied": False,
        "tracks": written,
    }
    fixtures.mkdir(parents=True, exist_ok=True)
    (fixtures / "tracks.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    for name, info in written.items():
        print(
            f"{name} stream={info['stream_index']} audio_index={info['audio_index']} "
            f"start={info['start_time']} duration={info['duration']} -> {info['wav']}"
        )


if __name__ == "__main__":
    try:
        main(sys.argv[1:])
    except subprocess.CalledProcessError as exc:
        sys.stderr.write(exc.stderr or "")
        raise
