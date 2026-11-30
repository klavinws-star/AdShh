[![AdShh - More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

[Открыть интерактивную презентацию](https://klavinws-star.github.io/AdShh/) · [HTML-версия для просмотра офлайн](docs/index.html)

**More music. Less noise.**

Персональный аудиоассистент для Windows. Автоматически заглушает рекламные паузы и возвращает звук, когда музыка продолжается. Управление воспроизведением, любимые треки, обложки и живой маскот - в одной компактной панели.

![AdShh RC1 - desktop idle](docs/media/desktop-idle.png)

[Анимация маскота](cmd/adshh/assets/atelier/approved-idle.gif)

[English](README.en.md) · [Архитектура](docs/architecture/overview.md) · [Этапы](docs/development/milestones.md) · [Тестирование](RC1-ACCEPTANCE.md) · [Roadmap](ROADMAP.md)

> 2.0.0-rc.1 / Windows 11 x64 / Экспериментальный предварительный релиз.

## Скачать

[Windows x64 - предварительный релиз](https://github.com/klavinws-star/AdShh/releases/tag/v2.0.0-rc.1) · [Все релизы](https://github.com/klavinws-star/AdShh/releases)

Распакуйте архив и запустите Setup.cmd. Прочитайте сведения о безопасности перед установкой.

## Возможности

- Автоматическое управление звуком без пропуска рекламы.
- Нативная панель Windows, медиаконтроллер и обложки.
- Сохранение любимых треков (экспериментально).
- Автозапуск, статистика и восстановление аудиосессий.
- Опциональное расширение Chrome/Edge.
- Графический установщик, откат и проверка подписанных пакетов.

## Инженерная часть

Go · Win32 · COM / Core Audio · WinRT · PowerShell · JavaScript / Manifest V3

~~~mermaid
flowchart LR
    A[Windows media signals] --> B[Classification]
    B --> C[Audio session worker]
    C --> D[Verified mute / restore]
    D --> E[Statistics and recovery]
    E --> F[Native UI]
    G[Browser extension] --> H[Native Messaging]
    H --> F
~~~

| Компонент | Назначение |
| --- | --- |
| cmd/adshh | Приложение, UI и Windows-адаптеры |
| internal/audio | Логика аудиосессий |
| internal/artwork | Декодирование обложек и ограничения размеров |
| internal/recovery | Журнал и безопасное восстановление аудиосессий |
| internal/storage | Атомарная запись и фоновое сохранение |
| browser-extension | Расширение Chromium |
| installer | Установка, обновление и откат |
| scripts | Проверки для разработчика |
| docs | Архитектура и этапы |



## Проверки

208 Go-тестов и подтестов, 12 браузерных тестов, 10 проверок обновлений. Реальная установка, удаление, повторная установка и локальная связь Chrome подтверждены на Windows 11 x64. [Шаблон GitHub Actions](docs/ci/build.yml) подготовлен; удалённый CI пока не активирован из-за отсутствия разрешения workflow.

## Сборка

~~~powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
~~~

## Статус распространения

Независимый проект, не аффилированный со Spotify. Приложение работает на уровне системного звука. Сборка не подписана издателем. Автоматическое заглушение может противоречить правилам Spotify; предварительный релиз не означает соответствия этим правилам. Лицензия пока не утверждена. См. [условия](docs/distribution.md) и [безопасность](SECURITY.md).

