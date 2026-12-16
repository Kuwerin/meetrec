# process-recording Specification

## Purpose

Проводит одну запись от исходного файла до транскрипта и, если summary не отключён, до summary, не изменяя исходник.

## Requirements

### Requirement: Process runs the local pipeline
Команда `meetrec process <file>` SHALL проверить файл и выбрать режим по аудиодорожкам. Если среди них есть `Microphone` и `Desktop`, команда SHALL локально транскрибировать обе одним процессом с одной загрузкой модели, диаризовать только desktop и записать транскрипт. Если аудиодорожка ровно одна, команда SHALL транскрибировать её один раз и диаризовать её же. В остальных случаях команда MUST завершиться с ненулевым кодом до транскрибации и назвать найденные аудиодорожки.

#### Scenario: Existing multi-track recording
- **WHEN** пользователь запускает `meetrec process` для существующего файла с дорожками Microphone и Desktop
- **THEN** команда записывает `transcript.md`, удаляет промежуточные файлы и печатает идентификатор записи

#### Scenario: Named pair plus another audio stream
- **WHEN** в файле есть дорожки Microphone и Desktop и ещё хотя бы одна аудиодорожка
- **THEN** команда обрабатывает только Microphone и Desktop и записывает `transcript.md`

#### Scenario: Single audio stream
- **WHEN** пользователь запускает `meetrec process` для файла с ровно одной аудиодорожкой
- **THEN** команда транскрибирует и диаризует эту дорожку, записывает `transcript.md`, удаляет промежуточные файлы и печатает идентификатор записи

#### Scenario: Several audio streams without the named pair
- **WHEN** в файле больше одной аудиодорожки и нет обеих имён Microphone и Desktop
- **THEN** команда завершается с ненулевым кодом до транскрибации и перечисляет найденные аудиодорожки

#### Scenario: No audio stream
- **WHEN** в файле нет аудиодорожек
- **THEN** команда завершается с ненулевым кодом до транскрибации и сообщает, что аудиодорожек нет

### Requirement: Source recording stays unchanged
Команда `meetrec process` MUST NOT изменять исходный файл.

#### Scenario: Process finishes or fails
- **WHEN** `process` завершается успешно или с ошибкой
- **THEN** содержимое исходной записи остаётся прежним

### Requirement: Fully local mode
Флаг `--no-summary` SHALL выполнять пайплайн без вызова API summary.

#### Scenario: Summary disabled
- **WHEN** пользователь запускает `meetrec process <file> --no-summary`
- **THEN** транскрипт записан, а API summary не вызывается

### Requirement: Summary failure does not repeat ML
Ошибка summary MUST NOT запускать транскрибацию или диаризацию повторно.

#### Scenario: Summary API fails after transcript is saved
- **WHEN** транскрипт уже записан и запрос summary завершается ошибкой
- **THEN** файлы транскрипта остаются, а ML-этапы для этой ошибки не повторяются

### Requirement: Finished recording keeps only markdown
После записанного транскрипта каталог записи SHALL содержать только markdown-файлы.

#### Scenario: Transcript is saved
- **WHEN** склейка записала `transcript.md`
- **THEN** WAV, JSON и `source.path` из каталога записи удалены

#### Scenario: A stage fails before the transcript
- **WHEN** этап до склейки упал
- **THEN** уже записанные файлы этого этапа остаются в каталоге записи

### Requirement: Cancellation stops child processes
Отмена `process` MUST завершать дочерние процессы.

#### Scenario: User cancels during ML
- **WHEN** пользователь отменяет `meetrec process` во время дочернего процесса
- **THEN** команда завершает этот процесс и сама заканчивается

### Requirement: Logs omit transcript text and secrets
Логи `process` MUST NOT содержать текст транскрипта и значения секретов.

#### Scenario: Pipeline logs progress
- **WHEN** `process` пишет ход выполнения
- **THEN** в логе есть этапы и пути, и нет текста реплик и секретов

### Requirement: Speech stages stay on local models
Транскрибация и диаризация MUST выполняться локальными моделями и MUST NOT вызывать платные speech API.

#### Scenario: Process handles a recording
- **WHEN** `meetrec process` транскрибирует и диаризует запись
- **THEN** речь обрабатывается локально, без платного speech API

### Requirement: Stage failure reports the error
Когда этап `process` завершается ошибкой, stderr SHALL содержать текст этой ошибки и MUST NOT содержать текст транскрипта и значения секретов.

#### Scenario: Extract fails
- **WHEN** извлечение дорожек завершается ошибкой
- **THEN** stderr содержит текст этой ошибки и не содержит секрет

#### Scenario: A later stage fails
- **WHEN** транскрибация, диаризация, склейка или summary завершается ошибкой
- **THEN** stderr содержит текст ошибки этого этапа и не содержит текст реплики
