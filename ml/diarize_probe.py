"""Diarize the desktop WAV on CPU, then MPS. Microphone is not diarized."""

from __future__ import annotations

import json
import os
import resource
import subprocess
import sys
import time
import traceback
from importlib.metadata import version
from pathlib import Path

os.environ["PYANNOTE_METRICS_ENABLED"] = "0"
os.environ.setdefault("HF_HUB_DISABLE_TELEMETRY", "1")

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = Path(__file__).resolve().parent / "fixtures"
WAV = FIXTURES / "desktop.wav"
MODEL = "pyannote/speaker-diarization-community-1"


def rss_bytes() -> int:
    return int(resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)


def turns_of(annotation) -> list[dict]:
    rows = []
    if annotation is None:
        return rows
    for turn, speaker in annotation:
        rows.append(
            {
                "start": float(turn.start),
                "end": float(turn.end),
                "speaker": str(speaker),
            }
        )
    return rows


def overlap_count(rows: list[dict]) -> int:
    count = 0
    for i, left in enumerate(rows):
        for right in rows[i + 1 :]:
            if right["start"] >= left["end"]:
                continue
            if left["start"] < right["end"] and right["start"] < left["end"]:
                if left["speaker"] != right["speaker"]:
                    count += 1
    return count


def load_repo_env() -> None:
    path = ROOT / ".env"
    if not path.is_file():
        return
    for raw in path.read_text(encoding="utf-8").splitlines():
        line = raw.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, value = line.split("=", 1)
        key = key.strip()
        if key.startswith("export "):
            key = key.removeprefix("export ").strip()
        value = value.strip()
        if len(value) >= 2 and value[0] == value[-1] and value[0] in {'"', "'"}:
            value = value[1:-1]
        if key and key not in os.environ:
            os.environ[key] = value


def token_from_env() -> str | None:
    load_repo_env()
    token = os.environ.get("HF_TOKEN") or os.environ.get("HUGGING_FACE_HUB_TOKEN")
    if token:
        return token
    return None


def write_status(payload: dict) -> None:
    FIXTURES.mkdir(parents=True, exist_ok=True)
    (FIXTURES / "diarization_status.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )


def run_device(device_name: str) -> dict:
    import torch
    from pyannote.audio import Pipeline

    if not WAV.is_file():
        raise SystemExit(f"missing {WAV}; run extract_tracks.py first")
    token = token_from_env()
    if not token:
        raise SystemExit("HF_TOKEN is unset")

    started_load = time.perf_counter()
    pipeline = Pipeline.from_pretrained(MODEL, token=token)
    if pipeline is None:
        raise RuntimeError(f"Pipeline.from_pretrained returned None for {MODEL}")
    load_seconds = time.perf_counter() - started_load
    pipeline.to(torch.device(device_name))

    started = time.perf_counter()
    output = pipeline(str(WAV))
    elapsed = time.perf_counter() - started
    regular = turns_of(output.speaker_diarization)
    exclusive = turns_of(getattr(output, "exclusive_speaker_diarization", None))
    return {
        "status": "completed",
        "device": device_name,
        "model": MODEL,
        "load_seconds": round(load_seconds, 3),
        "infer_seconds": round(elapsed, 3),
        "peak_rss_bytes": rss_bytes(),
        "speakers": sorted({row["speaker"] for row in regular}),
        "regular_turns": len(regular),
        "exclusive_turns": len(exclusive),
        "regular_overlaps": overlap_count(regular),
        "exclusive_overlaps": overlap_count(exclusive),
        "speaker_diarization": regular,
        "exclusive_speaker_diarization": exclusive,
        "package_versions": {
            "pyannote.audio": version("pyannote.audio"),
            "torch": version("torch"),
        },
    }


def run_child(device_name: str) -> dict:
    dest = FIXTURES / f"diarization_{device_name}.json"
    proc = subprocess.run(
        [
            sys.executable,
            str(Path(__file__).resolve()),
            "--fixtures",
            str(FIXTURES),
            "--device",
            device_name,
        ],
        capture_output=True,
        text=True,
    )
    if dest.is_file():
        payload = json.loads(dest.read_text(encoding="utf-8"))
        if proc.returncode != 0:
            payload["returncode"] = proc.returncode
            payload["stderr"] = (proc.stderr or "")[-4000:]
        return payload
    return {
        "status": "failed",
        "device": device_name,
        "returncode": proc.returncode,
        "stderr": (proc.stderr or "")[-4000:],
        "stdout": (proc.stdout or "")[-1000:],
    }


def choose_wav(fixtures: Path) -> Path:
    """Pick the diarization WAV before any model load."""
    single = fixtures / "single.wav"
    if single.is_file():
        return single
    return fixtures / "desktop.wav"


def consume_fixtures(argv: list[str]) -> list[str]:
    global FIXTURES, WAV
    kept: list[str] = []
    index = 0
    while index < len(argv):
        if argv[index] == "--fixtures" and index + 1 < len(argv):
            FIXTURES = Path(argv[index + 1]).expanduser().resolve()
            WAV = choose_wav(FIXTURES)
            index += 2
            continue
        kept.append(argv[index])
        index += 1
    return kept


def main(argv: list[str]) -> None:
    argv = consume_fixtures(argv)
    if not WAV.is_file():
        raise SystemExit(f"missing {WAV}; run extract_tracks.py first")

    if "--device" in argv:
        device_name = argv[argv.index("--device") + 1]
        try:
            payload = run_device(device_name)
        except Exception:
            payload = {
                "status": "failed",
                "device": device_name,
                "traceback": traceback.format_exc(),
            }
            dest = FIXTURES / f"diarization_{device_name}.json"
            FIXTURES.mkdir(parents=True, exist_ok=True)
            dest.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
            raise SystemExit(1)
        dest = FIXTURES / f"diarization_{device_name}.json"
        FIXTURES.mkdir(parents=True, exist_ok=True)
        dest.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(
            f"{device_name} speakers={payload['speakers']} "
            f"infer={payload['infer_seconds']}s rss={payload['peak_rss_bytes']}"
        )
        return

    token = token_from_env()
    if not token:
        mps_available = None
        torch_version = None
        try:
            import torch
            from importlib.metadata import version

            mps_available = bool(torch.backends.mps.is_available())
            torch_version = version("torch")
        except Exception as exc:
            mps_available = f"import failed: {exc}"
        status = {
            "status": "blocked",
            "reason": "HF_TOKEN and HUGGING_FACE_HUB_TOKEN are unset",
            "model": MODEL,
            "microphone_diarized": False,
            "mps_available": mps_available,
            "torch": torch_version,
            "cpu_ran": False,
            "mps_ran": False,
        }
        write_status(status)
        print(
            f"diarization blocked: HF_TOKEN is unset; mps_available={mps_available}"
        )
        raise SystemExit(2)

    import torch

    devices = ["cpu"]
    if torch.backends.mps.is_available():
        devices.append("mps")
    else:
        devices.append("mps-unavailable")

    results = {}
    for device_name in devices:
        if device_name == "mps-unavailable":
            results["mps"] = {"status": "skipped", "reason": "torch.backends.mps.is_available() is false"}
            continue
        print(f"running {device_name}")
        results[device_name] = run_child(device_name)

    status = {
        "status": "completed" if any(item.get("status") == "completed" for item in results.values()) else "failed",
        "model": MODEL,
        "microphone_diarized": False,
        "devices": {name: {"status": item.get("status"), "device": item.get("device")} for name, item in results.items()},
        "results": results,
    }
    write_status(status)
    print(json.dumps(status["devices"], ensure_ascii=False))


if __name__ == "__main__":
    main(sys.argv[1:])
