"""Transcribe microphone and desktop WAVs in one process and record timings."""

from __future__ import annotations

import json
import resource
import sys
import time
import wave
from importlib.metadata import version
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "poc" / "fixtures"
MIN_SILENCE_SECONDS = 0.3
MODEL = "mlx-community/whisper-large-v3-turbo"
INITIAL_PROMPT = (
    "Встреча на русском языке. Технические термины: Kafka, PostgreSQL, API, Go, polling, дедупликация."
)


def rss_bytes() -> int:
    # macOS reports ru_maxrss in bytes.
    return int(resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)


def segment_view(segment: dict) -> dict:
    words = []
    for word in segment.get("words") or []:
        words.append(
            {
                "start": word.get("start"),
                "end": word.get("end"),
                "text": word.get("word"),
            }
        )
    return {
        "start": segment.get("start"),
        "end": segment.get("end"),
        "text": (segment.get("text") or "").strip(),
        "no_speech_prob": segment.get("no_speech_prob"),
        "avg_logprob": segment.get("avg_logprob"),
        "compression_ratio": segment.get("compression_ratio"),
        "words": words,
    }


def wav_duration(path: Path) -> float:
    with wave.open(str(path)) as handle:
        return handle.getnframes() / handle.getframerate()


def silence_gaps(segments: list[dict], duration: float) -> list[dict]:
    gaps = []
    cursor = 0.0
    for segment in segments:
        start = float(segment["start"])
        end = float(segment["end"])
        gap = start - cursor
        if gap >= MIN_SILENCE_SECONDS:
            gaps.append(
                {
                    "start": round(cursor, 3),
                    "end": round(start, 3),
                    "seconds": round(gap, 3),
                }
            )
        cursor = max(cursor, end)
    tail = duration - cursor
    if tail >= MIN_SILENCE_SECONDS:
        gaps.append(
            {
                "start": round(cursor, 3),
                "end": round(duration, 3),
                "seconds": round(tail, 3),
            }
        )
    return gaps


def fixtures_from_argv(argv: list[str]) -> Path:
    fixtures = FIXTURES
    index = 0
    while index < len(argv):
        if argv[index] == "--fixtures" and index + 1 < len(argv):
            fixtures = Path(argv[index + 1]).expanduser()
            index += 2
            continue
        raise SystemExit(f"unknown argument: {argv[index]}")
    return fixtures


def text_stats(segments: list[dict]) -> dict:
    texts = [segment["text"] for segment in segments]
    blob = " ".join(texts)
    words = [word for segment in segments for word in segment["words"]]
    cyrillic = sum(1 for ch in blob if "а" <= ch.lower() <= "я" or ch.lower() == "ё")
    latin = sum(1 for ch in blob if "a" <= ch.lower() <= "z")
    missing_times = sum(1 for word in words if word["start"] is None or word["end"] is None)
    return {
        "segments": len(segments),
        "words": len(words),
        "cyrillic_chars": cyrillic,
        "latin_chars": latin,
        "words_missing_timestamps": missing_times,
        "first_start": segments[0]["start"] if segments else None,
        "last_end": segments[-1]["end"] if segments else None,
    }


def track_order(fixtures: Path) -> tuple[str, ...]:
    """WAV stems to transcribe. Single mode never names the microphone file."""
    path = fixtures / "tracks.json"
    if path.is_file():
        doc = json.loads(path.read_text(encoding="utf-8"))
        if doc.get("mode") == "single":
            return ("single",)
    return ("microphone", "desktop")


def main(argv: list[str] | None = None) -> None:
    fixtures = fixtures_from_argv(list(argv or []))
    import importlib
    import sys

    import mlx_whisper

    importlib.import_module("mlx_whisper.transcribe")
    transcribe_mod = sys.modules["mlx_whisper.transcribe"]

    load_calls: list[dict] = []
    real_load = transcribe_mod.load_model

    def timed_load(path_or_hf_repo: str, dtype):
        started = time.perf_counter()
        model = real_load(path_or_hf_repo, dtype)
        load_calls.append(
            {
                "path_or_hf_repo": path_or_hf_repo,
                "seconds": round(time.perf_counter() - started, 3),
            }
        )
        return model

    transcribe_mod.load_model = timed_load

    tracks = {}
    for name in track_order(fixtures):
        wav = fixtures / f"{name}.wav"
        if not wav.is_file():
            raise SystemExit(f"missing {wav}; run extract_tracks.py first")
        rss_before = rss_bytes()
        started = time.perf_counter()
        loads_before = len(load_calls)
        result = mlx_whisper.transcribe(
            str(wav),
            path_or_hf_repo=MODEL,
            verbose=False,
            word_timestamps=True,
            initial_prompt=INITIAL_PROMPT,
            hallucination_silence_threshold=2.0,
            no_speech_threshold=0.6,
            language="ru",
            task="transcribe",
        )
        elapsed = time.perf_counter() - started
        duration = wav_duration(wav)
        load_seconds = sum(
            call["seconds"] for call in load_calls[loads_before:]
        )
        infer_seconds = max(0.0, elapsed - load_seconds)
        segments = [segment_view(segment) for segment in result.get("segments") or []]
        speaker_id = "ME" if name == "microphone" else None
        utterances = [
            {
                "start": segment["start"],
                "end": segment["end"],
                "speaker_id": speaker_id,
                "text": segment["text"],
            }
            for segment in segments
            if segment["text"]
        ]
        tracks[name] = {
            "wav": str(wav),
            "language": result.get("language"),
            "duration_seconds": round(duration, 3),
            "elapsed_seconds": round(elapsed, 3),
            "load_seconds": round(load_seconds, 3),
            "infer_seconds": round(infer_seconds, 3),
            "rtf": round(infer_seconds / duration, 3) if duration else None,
            "model_loads_during_call": len(load_calls) - loads_before,
            "silence_gaps": silence_gaps(segments, duration),
            "rss_before_bytes": rss_before,
            "rss_after_bytes": rss_bytes(),
            "stats": text_stats(segments),
            "segments": segments,
            "utterances": utterances,
        }
        stats = tracks[name]["stats"]
        print(
            f"{name} elapsed={elapsed:.1f}s infer={infer_seconds:.1f}s "
            f"rtf={tracks[name]['rtf']} loads={tracks[name]['model_loads_during_call']} "
            f"segments={stats['segments']} words={stats['words']} "
            f"rss={tracks[name]['rss_after_bytes']}"
        )

    payload = {
        "model": MODEL,
        "initial_prompt_set": True,
        "word_timestamps": True,
        "language_option": "ru",
        "hallucination_silence_threshold": 2.0,
        "no_speech_threshold": 0.6,
        "min_silence_seconds": MIN_SILENCE_SECONDS,
        "package_versions": {
            "mlx-whisper": version("mlx-whisper"),
            "mlx": version("mlx"),
        },
        "model_load_calls": load_calls,
        "model_reloaded_for_second_track": "desktop" in tracks
        and tracks["desktop"]["model_loads_during_call"] > 0,
        "peak_rss_bytes": rss_bytes(),
        "tracks": tracks,
    }
    fixtures.mkdir(parents=True, exist_ok=True)
    (fixtures / "transcription.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )


if __name__ == "__main__":
    main(sys.argv[1:])
