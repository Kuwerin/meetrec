# Spec Delta

## Purpose

Проводит одну запись от исходного файла до транскрипта и, если summary не отключён, до summary, не изменяя исходник.

## ADDED Requirements

### Requirement: Process runs the local pipeline
Команда `meetrec process <file>` SHALL проверить файл, определить аудиодорожки, извлечь их, локально транскрибировать microphone и desktop одним процессом с одной загрузкой модели, диаризовать только desktop и записать транскрипт.

#### Scenario: Existing multi-track recording
- **WHEN** пользователь запускает `meetrec process` для существующего файла с дорожками Microphone и Desktop
- **THEN** команда записывает `transcript.md`, удаляет промежуточные файлы и печатает идентификатор записи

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
