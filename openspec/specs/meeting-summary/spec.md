# meeting-summary Specification

## Purpose

Строит русское summary по уже сохранённому транскрипту через модель DeepSeek, имя которой задаёт конфигурация.

## Requirements

### Requirement: Summary is written in Russian
Успешный summary SHALL записать `summary.md` на русском языке с кратким содержанием, решениями, договорённостями, открытыми вопросами, задачами и отдельно задачами `ME`. Других файлов, кроме `transcript.md` и `summary.md`, в каталоге записи не остаётся.

#### Scenario: Summary succeeds
- **WHEN** запрос summary завершается успешно
- **THEN** `summary.md` содержит эти разделы, а в каталоге записи лежат только `transcript.md` и `summary.md`

### Requirement: Model name comes from configuration
Имя модели в запросе summary SHALL браться из конфигурации, а не быть зашитым единственным вариантом в команде.

#### Scenario: Config sets the model
- **WHEN** в конфигурации задано имя модели и пользователь запускает summary
- **THEN** запрос уходит с этим именем модели

### Requirement: Prompt keeps terms and real tasks
Промпт summary MUST требовать оставлять технические термины как в транскрипте и не создавать задачу из описания текущего действия.

#### Scenario: Transcript has a heard term and an ongoing action
- **WHEN** строится запрос summary
- **THEN** промпт запрещает подменять термины и запрещает считать описание текущего действия задачей

### Requirement: Summarize does not run ML
Команда `meetrec summarize <recording-id>` MUST читать сохранённый транскрипт и MUST NOT запускать транскрибацию или диаризацию.

#### Scenario: Repeat summary
- **WHEN** пользователь запускает `meetrec summarize` для записи, у которой уже есть транскрипт
- **THEN** выполняется только запрос summary

### Requirement: Summarize without a transcript fails
Команда `meetrec summarize` MUST завершаться с ненулевым кодом, если у идентификатора нет транскрипта, и MUST NOT запускать ML.

#### Scenario: Unknown recording id
- **WHEN** пользователь передаёт идентификатор без сохранённого транскрипта
- **THEN** команда завершается с ненулевым кодом и не запускает ML
