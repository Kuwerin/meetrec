"""Speaker assignment checks for merge_probe. No models are loaded."""

from __future__ import annotations

import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import merge_probe


def write_case(tmp: Path, mic: list[dict], desk: list[dict], exclusive: list[dict]) -> None:
    def segments(words: list[dict]) -> list[dict]:
        if not words:
            return []
        return [{"start": words[0]["start"], "end": words[-1]["end"], "text": "", "words": words}]

    (tmp / "tracks.json").write_text(
        json.dumps(
            {
                "source": "synthetic",
                "source_copied": False,
                "tracks": {
                    "Microphone": {"name": "Microphone", "start_time": "0", "wav": "microphone.wav"},
                    "Desktop": {"name": "Desktop", "start_time": "0", "wav": "desktop.wav"},
                },
            }
        ),
        encoding="utf-8",
    )
    (tmp / "transcription.json").write_text(
        json.dumps(
            {
                "tracks": {
                    "microphone": {"segments": segments(mic)},
                    "desktop": {"segments": segments(desk)},
                }
            }
        ),
        encoding="utf-8",
    )
    (tmp / "diarization_mps.json").write_text(
        json.dumps(
            {
                "device": "mps",
                "model": "pyannote/speaker-diarization-community-1",
                "speaker_diarization": exclusive,
                "exclusive_speaker_diarization": exclusive,
            }
        ),
        encoding="utf-8",
    )


def run(tmp_path: Path, mic: list[dict], desk: list[dict], exclusive: list[dict]) -> list[dict]:
    write_case(tmp_path, mic, desk, exclusive)
    merge_probe.main(["--fixtures", str(tmp_path)])
    payload = json.loads((tmp_path / "transcript.json").read_text(encoding="utf-8"))
    return payload["utterances"]


def test_me_only_microphone_and_duplicate_kept(tmp_path: Path) -> None:
    word = {"start": 0.1, "end": 0.8, "text": " привет"}
    exclusive = [{"start": 0.0, "end": 2.0, "speaker": "SPEAKER_00"}]
    utterances = run(tmp_path, [word], [dict(word)], exclusive)
    assert len(utterances) == 2
    assert {item["speaker_id"] for item in utterances} == {"ME", "SPEAKER_01"}
    assert all(item["speaker_id"] != "ME" or item["track"] == "microphone" for item in utterances)
    assert [item["text"] for item in utterances] == ["привет", "привет"]


def test_speaker_ids_stable_and_unknown(tmp_path: Path) -> None:
    exclusive = [
        {"start": 0.0, "end": 2.0, "speaker": "SPEAKER_00"},
        {"start": 3.0, "end": 5.0, "speaker": "SPEAKER_01"},
        {"start": 8.0, "end": 9.0, "speaker": "SPEAKER_00"},
    ]
    desk = [
        {"start": 0.2, "end": 0.8, "text": " раз"},
        {"start": 3.2, "end": 3.8, "text": " два"},
        {"start": 8.1, "end": 8.6, "text": " снова"},
        {"start": 12.0, "end": 12.4, "text": " вне"},
    ]
    utterances = run(tmp_path, [], desk, exclusive)
    by_text = {item["text"]: item["speaker_id"] for item in utterances}
    assert by_text["раз"] == "SPEAKER_01"
    assert by_text["снова"] == "SPEAKER_01"
    assert by_text["два"] == "SPEAKER_02"
    assert by_text["вне"] == "UNKNOWN"
    assert all(item["speaker_id"] != "ME" for item in utterances)


def test_single_track_speakers_pause_and_no_me(tmp_path: Path) -> None:
    exclusive = [
        {"start": 0.0, "end": 2.0, "speaker": "SPEAKER_00"},
        {"start": 4.0, "end": 6.0, "speaker": "SPEAKER_01"},
        {"start": 8.0, "end": 9.0, "speaker": "SPEAKER_00"},
    ]
    words = [
        {"start": 0.1, "end": 0.4, "text": " раз"},
        {"start": 1.6, "end": 1.9, "text": " пауза"},
        {"start": 4.2, "end": 4.8, "text": " два"},
        {"start": 8.1, "end": 8.5, "text": " снова"},
        {"start": 12.0, "end": 12.4, "text": " вне"},
    ]
    (tmp_path / "tracks.json").write_text(
        json.dumps(
            {
                "mode": "single",
                "tracks": {"Single": {"name": "Single", "start_time": "0", "wav": "single.wav"}},
            }
        ),
        encoding="utf-8",
    )
    (tmp_path / "transcription.json").write_text(
        json.dumps(
            {
                "tracks": {
                    "single": {
                        "segments": [
                            {
                                "start": words[0]["start"],
                                "end": words[-1]["end"],
                                "text": "",
                                "words": words,
                            }
                        ]
                    }
                }
            }
        ),
        encoding="utf-8",
    )
    (tmp_path / "diarization_mps.json").write_text(
        json.dumps(
            {
                "exclusive_speaker_diarization": exclusive,
                "speaker_diarization": exclusive,
            }
        ),
        encoding="utf-8",
    )
    merge_probe.main(["--fixtures", str(tmp_path)])
    payload = json.loads((tmp_path / "transcript.json").read_text(encoding="utf-8"))
    utterances = payload["utterances"]
    assert [item["speaker_id"] for item in utterances] == [
        "SPEAKER_01",
        "SPEAKER_01",
        "SPEAKER_02",
        "SPEAKER_01",
        "UNKNOWN",
    ]
    assert [item["text"] for item in utterances] == ["раз", "пауза", "два", "снова", "вне"]
    assert all(item["speaker_id"] != "ME" for item in utterances)
    flat = [word["text"] for item in utterances for word in item["words"]]
    assert flat == [word["text"] for word in words]
    assert payload["checks"]["speaker_ids_stable"] is True


def test_track_order_and_diarization_wav(tmp_path: Path) -> None:
    import diarize_probe
    import transcribe_probe

    (tmp_path / "tracks.json").write_text(json.dumps({"mode": "single"}), encoding="utf-8")
    order = transcribe_probe.track_order(tmp_path)
    assert order == ("single",)
    assert "microphone" not in order
    (tmp_path / "tracks.json").write_text(json.dumps({"mode": "split"}), encoding="utf-8")
    assert transcribe_probe.track_order(tmp_path) == ("microphone", "desktop")

    (tmp_path / "desktop.wav").write_bytes(b"desk")
    (tmp_path / "single.wav").write_bytes(b"one")
    assert diarize_probe.choose_wav(tmp_path).name == "single.wav"
    (tmp_path / "single.wav").unlink()
    assert diarize_probe.choose_wav(tmp_path).name == "desktop.wav"
    source = Path(diarize_probe.__file__).read_text(encoding="utf-8")
    assert 'f"diarization_{device_name}.json"' in source
    main_body = source.split("def main", 1)[1]
    assert main_body.index("consume_fixtures") < main_body.index("run_device")
    assert "WAV = choose_wav(FIXTURES)" in source


def test_pause_splits_and_words_kept(tmp_path: Path) -> None:
    mic = [
        {"start": 0.0, "end": 0.4, "text": " а"},
        {"start": 2.0, "end": 2.4, "text": " б"},
    ]
    utterances = run(tmp_path, mic, [], [{"start": 0.0, "end": 1.0, "speaker": "SPEAKER_00"}])
    me = [item for item in utterances if item["speaker_id"] == "ME"]
    assert [item["text"] for item in me] == ["а", "б"]
    words = [word["text"] for item in me for word in item["words"]]
    assert words == [" а", " б"]
