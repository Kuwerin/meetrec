# desktop-ui Specification

## Purpose

Даёт окно, в котором выбирают запись, запускают транскрибацию с диаризацией и открывают папку результата, не показывая секреты.

## Requirements

### Requirement: Window uses a dark minimal theme
Окно SHALL использовать тёмную синюю палитру и минималистичную раскладку без лишних панелей.

#### Scenario: App opens
- **WHEN** пользователь открывает приложение
- **THEN** фон тёмный с синим оттенком, а на экране видны зона файла, кнопка запуска и журнал

### Requirement: Settings store both credentials
Шестерёнка в шапке SHALL открывать настройки с токеном Hugging Face, ключом OpenAI-compatible API, именем модели и base URL. Секрет MUST NOT печататься в журнале и MUST NOT возвращаться в форму целиком после сохранения.

#### Scenario: User saves a summary key
- **WHEN** пользователь сохраняет ключ summary и снова открывает настройки
- **THEN** поле показывает только факт, что ключ задан, а значение ключа в журнале отсутствует

#### Scenario: Default summary endpoint
- **WHEN** пользователь не менял model и base URL
- **THEN** summary идёт в `https://api.deepseek.com` с моделью `deepseek-chat`

### Requirement: File is chosen by drop or browse
Пользователь SHALL выбрать один файл перетаскиванием или кнопкой обзора. Кнопка «Transcribe & diarize» MUST быть недоступна, пока файл не выбран.

#### Scenario: File is dropped
- **WHEN** пользователь перетаскивает один файл в зону
- **THEN** имя файла видно, и кнопку запуска можно нажать

#### Scenario: No file yet
- **WHEN** файл ещё не выбран
- **THEN** кнопку «Transcribe & diarize» нажать нельзя

### Requirement: One action transcribes and diarizes
Кнопка «Transcribe & diarize» SHALL запустить `meetrec process` для выбранного файла. Если ключ summary задан, прогон включает summary. Если ключа нет, прогон SHALL идти с `--no-summary`, а журнал SHALL сообщить, что summary пропущен. Отдельной кнопки только для транскрибации нет.

#### Scenario: Summary key is set
- **WHEN** пользователь нажимает «Transcribe & diarize» и ключ summary задан
- **THEN** запускается process без `--no-summary`

#### Scenario: Summary key is missing
- **WHEN** пользователь нажимает «Transcribe & diarize» и ключ summary пуст
- **THEN** запускается process с `--no-summary`, и в журнале есть сообщение, что summary пропущен

### Requirement: Log shows time and stage duration
Журнал SHALL показывать строки stdout и stderr процесса. У каждой строки SHALL быть время прихода. Когда начинается следующий этап или прогон заканчивается, у предыдущего этапа SHALL быть видна длительность.

#### Scenario: Stages advance
- **WHEN** процесс печатает этап, а затем следующий этап
- **THEN** у первого этапа в журнале есть время начала и длительность

### Requirement: Log shows stage errors
Текст ошибки этапа, который напечатал процесс, SHALL появиться в журнале.

#### Scenario: Process prints an error
- **WHEN** stderr процесса содержит текст ошибки этапа
- **THEN** этот текст виден в журнале

### Requirement: Finder opens the recording folder
Кнопка «Open in Finder» SHALL появиться, когда в каталоге записи есть `transcript.md`, и SHALL открыть этот каталог. Исходный файл MUST NOT изменяться.

#### Scenario: Transcript is ready
- **WHEN** прогон записал `transcript.md`
- **THEN** пользователь нажимает «Open in Finder» и видит каталог этой записи

#### Scenario: Run fails before the transcript
- **WHEN** прогон упал до записи `transcript.md`
- **THEN** кнопки «Open in Finder» нет

### Requirement: One command builds the binary and the UI
Одна команда из корня репозитория SHALL собрать бинарник `meetrec` и приложение с окном. Собранное приложение SHALL содержать этот бинарник. README SHALL назвать ту же команду и как установить результат.

#### Scenario: Build from the repository root
- **WHEN** разработчик запускает команду сборки из корня репозитория
- **THEN** команда завершается успешно, на месте есть бинарник и приложение, а бинарник лежит внутри приложения

#### Scenario: README matches the command
- **WHEN** читатель открывает README
- **THEN** там указана та же команда сборки и шаг установки собранного приложения
