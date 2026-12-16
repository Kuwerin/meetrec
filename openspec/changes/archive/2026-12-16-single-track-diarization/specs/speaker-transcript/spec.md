# Spec Delta

## ADDED Requirements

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
