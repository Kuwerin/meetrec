# meetrec

Локальная обработка записей OBS: транскрипт со спикерами и summary. Речь распознаётся на машине. Если summary не отключено, текст отправляется в DeepSeek.

## Установка

Нужны Go, FFmpeg, FFprobe и [uv](https://docs.astral.sh/uv/).

```bash
make app
```

`make app` собирает бинарник и окно вместе. Откройте `dist/MeetRec.app` или скопируйте его в «Программы».

Проверенные версии моделей: `mlx-whisper==0.4.3`, `pyannote-audio==4.2.0`.

## Настройка

В окне кнопка-шестерёнка открывает поля **Hugging Face token** и **OpenAI-compatible API key**, а рядом — модель и base URL. Hugging Face token нужен локальной диаризации. OpenAI-compatible API key уходит в `{base_url}/chat/completions`. Если модель и base URL не менять, summary идёт в `https://api.deepseek.com` с моделью `deepseek-chat`.

Окно сохраняет секреты в `~/.meetrec/.env` (права `0600`), а модель и base URL — в `~/.meetrec/config.yaml`. Пустое поле секрета не стирает уже сохранённое значение. В форме и в журнале видно только «задан» или «не задан», само значение ключа не показывается.

Для запуска из терминала те же ключи можно положить в `.env` текущего каталога. Файл не коммитится.

```bash
HF_TOKEN=hf_...
DEEPSEEK_API_KEY=sk_...
```

Необязательный `config.yaml` в текущем каталоге:

```yaml
data_dir: /Users/you/.meetrec
deepseek:
  model: deepseek-chat
  base_url: https://api.deepseek.com
```

Если файла нет, данные лежат в `~/.meetrec`, модель summary — `deepseek-chat`.

Проверка окружения:

```bash
meetrec doctor
```

Команда пишет «задан» или «не задан» и не печатает сами ключи.

## Запуск

Полный прогон, включая summary:

```bash
meetrec process recording.mp4
```

Только распознавание, без запроса в DeepSeek:

```bash
meetrec process recording.mp4 --no-summary
```

Повторный summary по уже готовому транскрипту. Распознавание при этом не запускается:

```bash
meetrec summarize <recording-id>
```

`process` печатает `recording_id` до транскрибации. Когда транскрипт записан, в `<data_dir>/recordings/<id>/` остаётся только `transcript.md`. После summary рядом лежит `summary.md`, других файлов в каталоге нет. Исходный файл не изменяется и не копируется.

Если summary не собралось, транскрипт остаётся. Соберите его заново командой `summarize`, а не новым `process`.

Если в файле есть дорожки `Microphone` и `Desktop`, слова микрофона помечаются `ME`, а спикеры дорожки Desktop получают `SPEAKER_01`, `SPEAKER_02` и дальше. Лишняя дорожка рядом с этой парой не используется. Если аудиодорожка одна, метки `ME` нет: все слова идут в диаризацию как `SPEAKER_NN` или `UNKNOWN`. Несколько дорожек без пары `Microphone` и `Desktop` дают ошибку до транскрибации. Расширение файла роли не играет: `.mp4` и `.mov` различаются только потоками внутри. Если спикер не определён, ставится `UNKNOWN`. Одинаковая фраза на обеих дорожках пары сохраняется дважды.
