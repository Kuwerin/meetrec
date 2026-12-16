"""Send a local transcript to DeepSeek and store the summary with token cost."""

from __future__ import annotations

import json
import os
import sys
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "poc" / "fixtures"
API_URL = "https://api.deepseek.com/chat/completions"
MODEL = "deepseek-chat"
FALLBACK_MODEL = "deepseek-flash"

# Official DeepSeek price page, 16 Dec 2026. USD per 1M tokens.
# Peak hours: 01:00-04:00 and 06:00-10:00 UTC, Monday-Friday.
# Off-peak is half of peak. Weekends are off-peak. Public holidays are not detected.
FLASH_PRICE = {
    "cache_hit_input_peak": 0.006,
    "cache_hit_input_off_peak": 0.003,
    "cache_miss_input_peak": 0.3,
    "cache_miss_input_off_peak": 0.15,
    "output_peak": 1.2,
    "output_off_peak": 0.6,
    "source": "https://api-docs.deepseek.com/quick_start/pricing/",
}
# deepseek-chat is no longer on the official price page. LiteLLM still lists
# the direct DeepSeek price checked on 15 Dec 2026. No cache split.
CHAT_PRICE = {
    "input": 0.28,
    "output": 0.42,
    "source": "https://models.litellm.ai/models/deepseek-chat",
}

SYSTEM_PROMPT = """Ты разбираешь транскрипт рабочей встречи.
Ответь одним JSON-объектом со полями:
summary (строка на русском),
decisions (массив строк),
agreements (массив строк),
open_questions (массив строк),
tasks (массив строк),
me_tasks (массив строк, только задачи участника ME).
Бери только то, что прямо сказано в транскрипте.
Не добавляй факты, ответственных и сроки.
Не заменяй и не расшифровывай технические термины: оставляй их как в транскрипте, даже если слово похоже на оговорку.
Не превращай описание текущего действия в задачу. Задача — только явное поручение или договорённость что-то сделать.
Если ответственный или срок не названы, напиши «не указано».
Если раздел пуст, верни пустой массив.
SPEAKER_01, SPEAKER_02 и дальше — собеседники. ME — пользователь. UNKNOWN — спикер не определён."""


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


def is_peak(moment: datetime) -> bool:
    if moment.weekday() >= 5:
        return False
    hour = moment.hour
    return (1 <= hour < 4) or (6 <= hour < 10)


def cost_usd(model: str, usage: dict, moment: datetime) -> dict:
    prompt = int(usage.get("prompt_tokens") or 0)
    completion = int(usage.get("completion_tokens") or 0)
    hit = usage.get("prompt_cache_hit_tokens")
    miss = usage.get("prompt_cache_miss_tokens")
    peak = is_peak(moment)
    if model == FALLBACK_MODEL or str(model).startswith("deepseek-v4") or model == "deepseek-flash":
        band = "peak" if peak else "off_peak"
        hit_tokens = int(hit or 0)
        miss_tokens = int(miss if miss is not None else prompt)
        if miss is None and hit is None:
            miss_tokens = prompt
            hit_tokens = 0
        hit_price = FLASH_PRICE[f"cache_hit_input_{band}"]
        miss_price = FLASH_PRICE[f"cache_miss_input_{band}"]
        output_price = FLASH_PRICE[f"output_{band}"]
        usd = (
            hit_tokens * hit_price + miss_tokens * miss_price + completion * output_price
        ) / 1_000_000
        return {
            "usd": round(usd, 8),
            "band": band,
            "prices_per_million": {
                "cache_hit_input": hit_price,
                "cache_miss_input": miss_price,
                "output": output_price,
            },
            "source": FLASH_PRICE["source"],
            "holiday_adjustment": False,
        }
    usd = (prompt * CHAT_PRICE["input"] + completion * CHAT_PRICE["output"]) / 1_000_000
    return {
        "usd": round(usd, 8),
        "band": "flat",
        "prices_per_million": {
            "input": CHAT_PRICE["input"],
            "output": CHAT_PRICE["output"],
        },
        "source": CHAT_PRICE["source"],
        "holiday_adjustment": False,
    }


def request_summary(api_key: str, transcript: str, model: str) -> dict:
    body = {
        "model": model,
        "temperature": 0,
        "response_format": {"type": "json_object"},
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT},
            {"role": "user", "content": transcript},
        ],
    }
    data = json.dumps(body).encode("utf-8")
    request = urllib.request.Request(
        API_URL,
        data=data,
        headers={
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
        },
        method="POST",
    )
    try:
        with urllib.request.urlopen(request, timeout=120) as response:
            return json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"HTTP {exc.code}: {detail[:2000]}") from exc


def main(argv: list[str] | None = None) -> None:
    fixtures = fixtures_from_argv(list(argv or []))
    load_repo_env()
    api_key = os.environ.get("DEEPSEEK_API_KEY")
    if not api_key:
        raise SystemExit("DEEPSEEK_API_KEY is unset")
    transcript_path = fixtures / "transcript.md"
    if not transcript_path.is_file():
        raise SystemExit(f"missing {transcript_path}; run merge_probe.py first")
    transcript = transcript_path.read_text(encoding="utf-8")
    moment = datetime.now(timezone.utc)
    model_used = MODEL
    fallback_reason = None
    try:
        response = request_summary(api_key, transcript, MODEL)
    except RuntimeError as exc:
        message = str(exc)
        if "model" not in message.lower():
            raise
        fallback_reason = message
        model_used = FALLBACK_MODEL
        response = request_summary(api_key, transcript, FALLBACK_MODEL)

    content = response["choices"][0]["message"]["content"]
    usage = response.get("usage") or {}
    answered_model = response.get("model") or model_used
    try:
        parsed = json.loads(content)
    except json.JSONDecodeError:
        parsed = {"raw": content}
    payload = {
        "requested_model": MODEL,
        "model": answered_model,
        "fallback_reason": fallback_reason,
        "temperature": 0,
        "requested_at": moment.isoformat(),
        "usage": usage,
        "cost": cost_usd(answered_model, usage, moment),
        "summary": parsed,
    }
    fixtures.mkdir(parents=True, exist_ok=True)
    (fixtures / "summary.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(
        f"model={answered_model} prompt={usage.get('prompt_tokens')} "
        f"completion={usage.get('completion_tokens')} usd={payload['cost']['usd']}"
    )


if __name__ == "__main__":
    main(sys.argv[1:])
