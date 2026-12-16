# speaker-transcript Specification

## Purpose

Собирает слова микрофона и desktop на одну шкалу времени и ставит устойчивые метки спикеров без удаления повторов.

## Requirements

### Requirement: Microphone turns are ME
Каждое слово дорожки microphone SHALL получить метку `ME`.

#### Scenario: User speech is labeled
- **WHEN** склейка берёт слово из транскрипции microphone
- **THEN** реплика с этим словом имеет идентификатор `ME`

### Requirement: Desktop speakers use exclusive diarization
Слово desktop SHALL получить метку exclusive-интервала с наибольшим временным пересечением. Сырая метка SHALL сохранять один номер `SPEAKER_NN` на всю запись, начиная с `SPEAKER_01` по порядку первого интервала.

#### Scenario: Two desktop speakers
- **WHEN** exclusive-диаризация desktop содержит две сырые метки
- **THEN** они становятся `SPEAKER_01` и `SPEAKER_02`, и номер каждой не меняется до конца записи

### Requirement: Missing overlap is UNKNOWN
Слово desktop без пересечения с exclusive-интервалом SHALL получить метку `UNKNOWN`.

#### Scenario: Word falls outside diarization
- **WHEN** слово desktop не пересекается ни с одним exclusive-интервалом
- **THEN** реплика с этим словом имеет идентификатор `UNKNOWN`

### Requirement: Transcript has timestamps
Транскрипт SHALL хранить время начала и конца реплики. Markdown SHALL показывать начало как `HH:MM:SS`.

#### Scenario: Markdown line
- **WHEN** записан `transcript.md`
- **THEN** строка реплики имеет вид `[HH:MM:SS] <speaker>: <text>`

### Requirement: Overlapping turns are kept
Склейка MUST NOT удалять реплику из-за того, что тот же текст есть на другой дорожке.

#### Scenario: Same phrase on both tracks
- **WHEN** одна фраза распознана и на microphone, и на desktop
- **THEN** в транскрипте остаются обе реплики

### Requirement: Source words are preserved
Каждое слово дорожки MUST входить ровно в одну реплику этой дорожки.

#### Scenario: Merge completes
- **WHEN** склейка завершается
- **THEN** число и текст слов в репликах совпадают со словами транскрибации этой дорожки

### Requirement: Single-track turns are not ME
Слова единственной аудиодорожки MUST NOT получать метку `ME`.

#### Scenario: One shared track
- **WHEN** склейка берёт слова единственной аудиодорожки
- **THEN** ни одна реплика не имеет идентификатор `ME`

### Requirement: Single-track speakers use exclusive diarization
Слово единственной дорожки SHALL получить метку exclusive-интервала с наибольшим временным пересечением. Сырая метка SHALL сохранять один номер `SPEAKER_NN` на всю запись, начиная с `SPEAKER_01` по порядку первого интервала.

#### Scenario: Two speakers on one track
- **WHEN** exclusive-диаризация единственной дорожки содержит две сырые метки
- **THEN** они становятся `SPEAKER_01` и `SPEAKER_02`, и номер каждой не меняется до конца записи

### Requirement: Single-track gap is UNKNOWN
Слово единственной дорожки без пересечения с exclusive-интервалом SHALL получить метку `UNKNOWN`.

#### Scenario: Word falls outside diarization
- **WHEN** слово единственной дорожки не пересекается ни с одним exclusive-интервалом
- **THEN** реплика с этим словом имеет идентификатор `UNKNOWN`
