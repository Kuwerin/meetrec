# Spec Delta

## MODIFIED Requirements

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
