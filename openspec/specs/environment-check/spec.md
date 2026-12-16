# environment-check Specification

## Purpose

Проверяет, что на машине есть инструменты локального пайплайна и ключ summary, и не показывает секреты.

## Requirements

### Requirement: Doctor reports the toolchain
Команда `meetrec doctor` SHALL сообщить, доступны ли FFmpeg, FFprobe, Python-окружение локальных ML-моделей и ключ summary.

#### Scenario: All checks pass
- **WHEN** пользователь запускает `meetrec doctor` и все локальные инструменты доступны
- **THEN** команда завершается с кодом 0 и помечает каждую проверку как доступную

### Requirement: Doctor fails when a local tool is missing
Команда `meetrec doctor` MUST завершаться с ненулевым кодом, если отсутствует обязательный локальный инструмент.

#### Scenario: FFmpeg is missing
- **WHEN** пользователь запускает `meetrec doctor` и FFmpeg или FFprobe отсутствует
- **THEN** команда завершается с ненулевым кодом и называет отсутствующий инструмент

### Requirement: Doctor does not print secrets
Команда `meetrec doctor` MUST NOT печатать значения ключей и токенов.

#### Scenario: Summary key is set
- **WHEN** ключ summary задан в окружении или в `.env`
- **THEN** `doctor` сообщает только факт наличия ключа и не печатает его значение
