# Spec Delta

## ADDED Requirements

### Requirement: Transcripts folder opens from the window
Кнопка «Открыть расшифровки встреч» SHALL быть видна на главном экране без выбранного файла и без завершённого прогона. Нажатие SHALL открыть каталог `<data_dir>/recordings`. Если каталога нет, он SHALL быть создан и открыт. Кнопка «Open in Finder» MUST остаться отдельной и MUST открывать только каталог текущей записи.

#### Scenario: Window just opened
- **WHEN** пользователь открывает приложение и ещё не выбирал файл
- **THEN** кнопка «Открыть расшифровки встреч» видна, а «Open in Finder» скрыта

#### Scenario: Folder already has transcripts
- **WHEN** в `<data_dir>/recordings` уже лежат каталоги записей и пользователь нажимает «Открыть расшифровки встреч»
- **THEN** открывается этот каталог, и в нём видны каталоги записей

#### Scenario: Folder does not exist yet
- **WHEN** каталога `<data_dir>/recordings` ещё нет и пользователь нажимает «Открыть расшифровки встреч»
- **THEN** каталог создаётся и открывается

#### Scenario: Custom data directory
- **WHEN** в конфигурации задан свой `data_dir` и пользователь нажимает «Открыть расшифровки встреч»
- **THEN** открывается `<data_dir>/recordings` этого каталога, а не каталог по умолчанию
