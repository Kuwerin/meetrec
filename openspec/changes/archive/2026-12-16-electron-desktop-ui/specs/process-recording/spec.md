# Spec Delta

## ADDED Requirements

### Requirement: Stage failure reports the error
Когда этап `process` завершается ошибкой, stderr SHALL содержать текст этой ошибки и MUST NOT содержать текст транскрипта и значения секретов.

#### Scenario: Extract fails
- **WHEN** извлечение дорожек завершается ошибкой
- **THEN** stderr содержит текст этой ошибки и не содержит секрет

#### Scenario: A later stage fails
- **WHEN** транскрибация, диаризация, склейка или summary завершается ошибкой
- **THEN** stderr содержит текст ошибки этого этапа и не содержит текст реплики
