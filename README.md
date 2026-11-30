# AdShh

[![AdShh - More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

**Больше музыки. Меньше шума.**

Персональный аудиоассистент для Windows. Автоматически заглушает рекламные паузы и возвращает звук, когда музыка продолжается. Медиаконтроллер, обложки и живой маскот в одной компактной панели.

[**Скачать для Windows x64**](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip) · [Интерактивная демонстрация](https://klavinws-star.github.io/AdShh/) · [English](README.en.md)

**2.0.0 RC 1** · ZIP 5,7 МБ · Windows 11 x64 (проверено) · Предварительный релиз

[Архитектура](docs/architecture/overview.md) · [История разработки](docs/development/milestones.md) · [Тестирование](RC1-ACCEPTANCE.md) · [Roadmap](ROADMAP.md)

## Видеопрезентация

[![Посмотреть видеопрезентацию AdShh](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

45 секунд реальной демонстрации: автоматическое заглушение, возвращение звука, настройки, медиаконтроллер и статистика. [Смотреть со звуком](https://klavinws-star.github.io/AdShh/#product-film).

## Приложение

<table><tr><td width="38%"><img src="docs/media/desktop-idle.png" alt="Реальный интерфейс AdShh RC 1" width="100%"></td><td><strong>Тишина вместо рекламы</strong><p>Управление системным звуком без пропуска рекламы.</p><ul><li>Компактная нативная панель.</li><li>Работа в фоне.</li><li>Медиаконтроллер.</li><li>Локальная статистика.</li></ul><p>Слева реальный скриншот RC 1. Баннер выше — демонстрация.</p></td></tr></table>

## Установка

1. Скачайте [архив RC 1](https://github.com/klavinws-star/AdShh/releases/tag/v2.0.0-rc.1).
2. Распакуйте все файлы в одну папку.
3. Запустите Setup.cmd и следуйте инструкциям.

Сборка не подписана издателем. Не отключайте защиту Windows. [Безопасность](SECURITY.md) · [SHA-256 архива](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-SHA256SUMS.txt)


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

208 Go-тестов и подтестов, 12 браузерных тестов, 10 проверок обновлений прошли локально. На ранней сборке RC 1 проверены установка, удаление, повторная установка и локальная связь Chrome. Опубликованная сборка прошла тесты и проверку пакета; отдельная повторная установка ещё не проведена. [Шаблон GitHub Actions](docs/ci/build.yml) подготовлен; удалённый CI пока не активирован из-за отсутствия разрешения workflow.

## Развитие проекта

От первого прототипа и нативной панели до модульного аудиодвижка, восстановления сессий, браузерного расширения и установщика. [Хронология версий](CHANGELOG.md) · [Ключевые этапы](docs/development/milestones.md)

## Сборка

~~~powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
~~~

## Статус распространения

Независимый проект, не аффилированный со Spotify. Приложение работает на уровне системного звука. Сборка не подписана издателем. Автоматическое заглушение может противоречить правилам Spotify; предварительный релиз не означает соответствия этим правилам. Лицензия пока не утверждена. См. [условия](docs/distribution.md) и [безопасность](SECURITY.md).

