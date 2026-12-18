# meetrec

Локальная обработка записей OBS: транскрипт со спикерами и summary. Речь распознаётся на машине. Если summary не отключено, текст отправляется в DeepSeek.

![Окно MeetRec](docs/window.png)

![Настройки MeetRec](docs/settings.png)

## Установка

Нужны Go, FFmpeg, FFprobe и [uv](https://docs.astral.sh/uv/).

```bash
make app
```

`make app` собирает бинарник, каталог `ml` и окно вместе. Откройте `dist/MeetRec.app` или скопируйте его в «Программы». `uv` ставит зависимости распознавания при первом запуске.

Проверенные версии моделей: `mlx-whisper==0.4.3`, `pyannote-audio==4.2.0`.

## Настройка

Для запуска из терминала ключи можно положить в `.env` текущего каталога. Файл не коммитится.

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

`process` печатает `recording_id` до транскрибации. Когда транскрипт записан, в `<data_dir>/recordings/<id>/` остаётся только `transcript.md`. После summary рядом лежит `summary.md`.

Если в файле есть дорожки `Microphone` и `Desktop`, слова микрофона помечаются `ME`, а спикеры дорожки Desktop получают `SPEAKER_01`, `SPEAKER_02` и дальше. Лишняя дорожка рядом с этой парой не используется. Если аудиодорожка одна, метки `ME` нет: все слова идут в диаризацию как `SPEAKER_NN` или `UNKNOWN`. Несколько дорожек без пары `Microphone` и `Desktop` дают ошибку до транскрибации. Расширение файла роли не играет: `.mp4` и `.mov` различаются только потоками внутри. Если спикер не определён, ставится `UNKNOWN`.
