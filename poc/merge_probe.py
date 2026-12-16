"""Align microphone and desktop words onto one timeline.

Microphone words are ME. Desktop words take the exclusive diarization
interval with the largest time overlap. Both diarization kinds are kept.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "poc" / "fixtures"
PAUSE_SECONDS = 1.0


def overlap_seconds(start_a: float, end_a: float, start_b: float, end_b: float) -> float:
    return max(0.0, min(end_a, end_b) - max(start_a, start_b))


def contains_midpoint(interval: dict, midpoint: float) -> bool:
    return interval["start"] <= midpoint <= interval["end"]


def speaker_map(exclusive: list[dict]) -> dict[str, str]:
    ordered = sorted(
        enumerate(exclusive),
        key=lambda item: (item[1]["start"], item[1]["end"], item[0]),
    )
    mapping: dict[str, str] = {}
    for _, row in ordered:
        raw = row["speaker"]
        if raw not in mapping:
            mapping[raw] = f"SPEAKER_{len(mapping) + 1:02d}"
    return mapping


def normalize_turns(rows: list[dict], mapping: dict[str, str]) -> list[dict]:
    normalized = []
    for row in rows:
        normalized.append(
            {
                "start": row["start"],
                "end": row["end"],
                "speaker": mapping[row["speaker"]],
                "raw_speaker": row["speaker"],
            }
        )
    return normalized


def shift_turns(rows: list[dict], offset: float) -> list[dict]:
    shifted = []
    for row in rows:
        shifted.append(
            {
                "start": row["start"] + offset,
                "end": row["end"] + offset,
                "speaker": row["speaker"],
            }
        )
    return shifted


def assign_speaker(word: dict, intervals: list[dict]) -> str:
    best = None
    best_overlap = 0.0
    midpoint = (word["start"] + word["end"]) / 2
    for interval in intervals:
        current = overlap_seconds(
            word["start"], word["end"], interval["start"], interval["end"]
        )
        if best is None or current > best_overlap:
            best = interval
            best_overlap = current
            continue
        if current == 0 or current < best_overlap:
            continue
        candidate_has = contains_midpoint(interval, midpoint)
        best_has = contains_midpoint(best, midpoint)
        if candidate_has and not best_has:
            best = interval
            continue
        if best_has and not candidate_has:
            continue
        if interval["start"] < best["start"] or (
            interval["start"] == best["start"] and interval["end"] < best["end"]
        ):
            best = interval
    if best is None or best_overlap <= 0:
        return "UNKNOWN"
    return best["speaker"]


def track_words(segments: list[dict], offset: float, track: str, speaker_id: str | None, intervals: list[dict]) -> list[dict]:
    words = []
    for segment in segments:
        for word in segment.get("words") or []:
            start = word.get("start")
            end = word.get("end")
            if start is None or end is None:
                raise SystemExit(f"{track} word is missing timestamps: {word!r}")
            item = {
                "start": float(start) + offset,
                "end": float(end) + offset,
                "text": word.get("text") or "",
                "track": track,
            }
            if speaker_id is not None:
                item["speaker_id"] = speaker_id
            else:
                item["speaker_id"] = assign_speaker(item, intervals)
            words.append(item)
    return words


def group_words(words: list[dict]) -> list[dict]:
    if not words:
        return []
    ordered = sorted(words, key=lambda word: (word["start"], word["end"]))
    groups = [[ordered[0]]]
    for word in ordered[1:]:
        previous = groups[-1][-1]
        gap = word["start"] - previous["end"]
        if word["speaker_id"] == previous["speaker_id"] and gap <= PAUSE_SECONDS:
            groups[-1].append(word)
        else:
            groups.append([word])
    utterances = []
    for group in groups:
        utterances.append(
            {
                "start": group[0]["start"],
                "end": group[-1]["end"],
                "speaker_id": group[0]["speaker_id"],
                "track": group[0]["track"],
                "text": "".join(word["text"] for word in group).strip(),
                "words": group,
            }
        )
    return utterances


def stamp(seconds: float) -> str:
    whole = max(0, int(seconds))
    hours, remainder = divmod(whole, 3600)
    minutes, secs = divmod(remainder, 60)
    return f"{hours:02d}:{minutes:02d}:{secs:02d}"


def render_markdown(utterances: list[dict]) -> str:
    lines = [
        f"[{stamp(item['start'])}] {item['speaker_id']}: {item['text']}"
        for item in utterances
    ]
    return "\n".join(lines) + ("\n" if lines else "")


def extend_speaker_map(mapping: dict[str, str], rows: list[dict]) -> dict[str, str]:
    extended = dict(mapping)
    ordered = sorted(
        enumerate(rows),
        key=lambda item: (item[1]["start"], item[1]["end"], item[0]),
    )
    for _, row in ordered:
        raw = row["speaker"]
        if raw not in extended:
            extended[raw] = f"SPEAKER_{len(extended) + 1:02d}"
    return extended


def speaker_ids_stable(exclusive: list[dict], mapping: dict[str, str]) -> bool:
    expected = speaker_map(exclusive)
    return all(mapping.get(raw) == normalized for raw, normalized in expected.items())


def words_preserved(source: list[dict], utterances: list[dict], track: str) -> bool:
    flat = [
        word
        for utterance in utterances
        if utterance["track"] == track
        for word in utterance["words"]
    ]
    return [word["text"] for word in flat] == [word["text"] for word in source]


def chronological(utterances: list[dict]) -> bool:
    starts = [item["start"] for item in utterances]
    return starts == sorted(starts)


def me_only_from_microphone(utterances: list[dict]) -> bool:
    for item in utterances:
        if item["speaker_id"] == "ME" and item["track"] != "microphone":
            return False
        if item["track"] == "microphone" and item["speaker_id"] != "ME":
            return False
    return True


def overlapping_me(desktop_words: list[dict], microphone_words: list[dict]) -> int:
    count = 0
    for word in desktop_words:
        for other in microphone_words:
            if overlap_seconds(word["start"], word["end"], other["start"], other["end"]) > 0:
                count += 1
                break
    return count


def start_of(tracks: dict, name: str) -> float:
    raw = tracks["tracks"][name].get("start_time") or 0
    return float(raw)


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


def is_single(tracks: dict) -> bool:
    return tracks.get("mode") == "single"


def main(argv: list[str] | None = None) -> None:
    fixtures = fixtures_from_argv(list(argv or []))
    tracks = json.loads((fixtures / "tracks.json").read_text(encoding="utf-8"))
    transcription = json.loads((fixtures / "transcription.json").read_text(encoding="utf-8"))
    diarization = json.loads((fixtures / "diarization_mps.json").read_text(encoding="utf-8"))
    if is_single(tracks):
        merge_single(fixtures, tracks, transcription, diarization)
        return
    merge_split(fixtures, tracks, transcription, diarization)


def merge_split(fixtures: Path, tracks: dict, transcription: dict, diarization: dict) -> None:
    microphone_start = start_of(tracks, "Microphone")
    desktop_start = start_of(tracks, "Desktop")
    exclusive_raw = shift_turns(
        diarization.get("exclusive_speaker_diarization") or [], desktop_start
    )
    regular_raw = shift_turns(diarization.get("speaker_diarization") or [], desktop_start)
    mapping = extend_speaker_map(speaker_map(exclusive_raw), regular_raw)
    exclusive = normalize_turns(exclusive_raw, mapping)
    regular = normalize_turns(regular_raw, mapping)

    microphone_words = track_words(
        transcription["tracks"]["microphone"]["segments"],
        microphone_start,
        "microphone",
        "ME",
        exclusive,
    )
    desktop_words = track_words(
        transcription["tracks"]["desktop"]["segments"],
        desktop_start,
        "desktop",
        None,
        exclusive,
    )
    utterances = group_words(microphone_words) + group_words(desktop_words)
    utterances.sort(key=lambda item: (item["start"], 0 if item["track"] == "microphone" else 1, item["end"]))

    overlap_count = overlapping_me(desktop_words, microphone_words)
    checks = {
        "words_preserved_microphone": words_preserved(microphone_words, utterances, "microphone"),
        "words_preserved_desktop": words_preserved(desktop_words, utterances, "desktop"),
        "me_only_microphone": me_only_from_microphone(utterances),
        "chronological": chronological(utterances),
        "speaker_ids_stable": speaker_ids_stable(exclusive_raw, mapping),
        "microphone_words": len(microphone_words),
        "desktop_words": len(desktop_words),
        "desktop_words_overlapping_me": overlap_count,
        "desktop_overlap_ratio": round(overlap_count / len(desktop_words), 3) if desktop_words else 0.0,
        "unknown_words": sum(1 for word in desktop_words if word["speaker_id"] == "UNKNOWN"),
    }
    payload = {
        "source": tracks.get("source"),
        "pause_seconds": PAUSE_SECONDS,
        "offsets": {
            "microphone_start_seconds": microphone_start,
            "desktop_start_seconds": desktop_start,
            "delta_seconds": round(microphone_start - desktop_start, 6),
        },
        "speaker_map": mapping,
        "diarization": {
            "device": diarization.get("device"),
            "model": diarization.get("model"),
            "speaker_diarization": regular,
            "exclusive_speaker_diarization": exclusive,
        },
        "checks": checks,
        "utterances": utterances,
    }
    fixtures.mkdir(parents=True, exist_ok=True)
    (fixtures / "transcript.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    (fixtures / "transcript.md").write_text(render_markdown(utterances), encoding="utf-8")
    print(
        f"utterances={len(utterances)} me_overlap={checks['desktop_overlap_ratio']} "
        f"unknown={checks['unknown_words']} delta={payload['offsets']['delta_seconds']}"
    )
    required = (
        "words_preserved_microphone",
        "words_preserved_desktop",
        "me_only_microphone",
        "chronological",
        "speaker_ids_stable",
    )
    failed = [name for name in required if not checks[name]]
    if failed:
        print("checks failed: " + ", ".join(failed), file=sys.stderr)
        raise SystemExit(1)


def merge_single(fixtures: Path, tracks: dict, transcription: dict, diarization: dict) -> None:
    start = start_of(tracks, "Single")
    exclusive_raw = shift_turns(
        diarization.get("exclusive_speaker_diarization") or [], start
    )
    regular_raw = shift_turns(diarization.get("speaker_diarization") or [], start)
    mapping = extend_speaker_map(speaker_map(exclusive_raw), regular_raw)
    exclusive = normalize_turns(exclusive_raw, mapping)
    regular = normalize_turns(regular_raw, mapping)
    words = track_words(
        transcription["tracks"]["single"]["segments"],
        start,
        "single",
        None,
        exclusive,
    )
    utterances = group_words(words)
    utterances.sort(key=lambda item: (item["start"], item["end"]))
    checks = {
        "words_preserved_single": words_preserved(words, utterances, "single"),
        "no_me": all(item["speaker_id"] != "ME" for item in utterances),
        "chronological": chronological(utterances),
        "speaker_ids_stable": speaker_ids_stable(exclusive_raw, mapping),
        "single_words": len(words),
        "unknown_words": sum(1 for word in words if word["speaker_id"] == "UNKNOWN"),
    }
    payload = {
        "source": tracks.get("source"),
        "mode": "single",
        "pause_seconds": PAUSE_SECONDS,
        "offsets": {"single_start_seconds": start},
        "speaker_map": mapping,
        "diarization": {
            "device": diarization.get("device"),
            "model": diarization.get("model"),
            "speaker_diarization": regular,
            "exclusive_speaker_diarization": exclusive,
        },
        "checks": checks,
        "utterances": utterances,
    }
    fixtures.mkdir(parents=True, exist_ok=True)
    (fixtures / "transcript.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    (fixtures / "transcript.md").write_text(render_markdown(utterances), encoding="utf-8")
    print(f"utterances={len(utterances)} unknown={checks['unknown_words']}")
    required = (
        "words_preserved_single",
        "no_me",
        "chronological",
        "speaker_ids_stable",
    )
    failed = [name for name in required if not checks[name]]
    if failed:
        print("checks failed: " + ", ".join(failed), file=sys.stderr)
        raise SystemExit(1)


if __name__ == "__main__":
    main(sys.argv[1:])
