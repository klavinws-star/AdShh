<div align="center">

[![AdShh — More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

## Музыка продолжается. Рекламный шум затихает.

AdShh — компактный аудиоассистент для Windows.<br>
Автоматическое заглушение рекламных пауз и удобное управление музыкой.

<br>

**[Скачать AdShh](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip)** &nbsp; · &nbsp; **[Интерактивная демонстрация](https://klavinws-star.github.io/AdShh/)**

<sub>2.0 RC 1 &nbsp; / &nbsp; Windows 11 x64 (проверено) &nbsp; / &nbsp; 5,7 МБ &nbsp; / &nbsp; Preview</sub>

[English](README.en.md) &nbsp; · &nbsp; [История разработки](docs/development/milestones.md) &nbsp; · &nbsp; [Архитектура](docs/architecture/overview.md)

</div>

<br>

## 01 / В действии

[![Видеопрезентация AdShh](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

<div align="center">

**[▶ Смотреть ролик со звуком](https://klavinws-star.github.io/AdShh/#product-film)**

<sub>45 секунд · интерфейс, заглушение, настройки и медиаконтроль</sub>

</div>

<br>


## 02 / Одно окно. Больше возможностей.

<table>
<tr>
<td width="37%" align="center"><img src="docs/media/desktop-idle.png" width="290" alt="Интерфейс AdShh RC 1"></td>
<td width="63%">
<h3>Тишина без лишних действий</h3>
<p>AdShh работает в фоне и управляет системным звуком, не пропуская рекламу.</p>
<p><strong>Автозаглушение</strong><br>Звук возвращается автоматически после рекламной паузы.</p>
<p><strong>Медиаконтроль</strong><br>Треки, обложки и воспроизведение в компактной панели.</p>
<p><strong>Персонализация</strong><br>Настройки, автозапуск, статистика и живой маскот.</p><p><strong>В браузере</strong><br>Опциональное расширение Chrome и Edge.</p>
</td>
</tr>
</table>

<sub>На скриншоте — приложение RC 1. Верхняя карточка демонстрирует принцип работы.</sub>

<br>

## 03 / Установка

**[Скачать ZIP для Windows x64](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip)**

1. Распакуйте архив полностью.
2. Запустите `Setup.cmd`.
3. Следуйте инструкциям установщика.

<sub>Предварительная сборка без цифровой подписи. Не отключайте защиту Windows. [SHA-256](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-SHA256SUMS.txt) · [Безопасность](SECURITY.md)</sub>

<br>

## 04 / Архитектура

**Go · Win32 · Core Audio · COM · WinRT · PowerShell · JavaScript**

Нативная архитектура, отдельные модули аудиосессий, декодирования обложек, хранения данных и восстановления звука. Опциональное расширение Chromium, установщик с откатом, проверка подписанных пакетов.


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
| [cmd/adshh](cmd/adshh) | Приложение, UI и Windows-адаптеры |
| [internal/audio](internal/audio) | Логика аудиосессий |
| [internal/artwork](internal/artwork) | Декодирование обложек и ограничения размеров |
| [internal/recovery](internal/recovery) | Журнал и безопасное восстановление аудиосессий |
| [internal/storage](internal/storage) | Атомарная запись и фоновое сохранение |
| [browser-extension](browser-extension) | Расширение Chromium |
| [installer](installer) | Установка, обновление и откат |
| [scripts](scripts) | Проверки для разработчика |
| [docs](docs) | Архитектура и этапы |



## 05 / Надёжность и тестирование

<table>
<tr>
<td align="center" width="33%"><h2>208</h2><strong>Go</strong><br><sub>тесты и подтесты</sub></td>
<td align="center" width="33%"><h2>12</h2><strong>Chromium</strong><br><sub>браузерные тесты</sub></td>
<td align="center" width="33%"><h2>10</h2><strong>Update Trust</strong><br><sub>проверки обновлений</sub></td>
</tr>
</table>

Все перечисленные проверки пройдены локально. На ранней сборке RC 1 проверены установка, удаление, сохранение настроек и связь с Chrome. Опубликованная сборка прошла тесты и проверку пакета; отдельная повторная установка и измерение задержки на реальной рекламе ещё впереди.

[Отчёт RC 1](RC1-ACCEPTANCE.md) · [Шаблон CI](docs/ci/build.yml) (пока не активирован)

<br>

## 06 / От идеи до RC 1

| Этап | Результат |
| :--- | :--- |
| Прототип | Управление аудиосессиями Windows |
| Аудиодвижок | Распознавание пауз и подтверждение состояния звука |
| Atelier | Нативный интерфейс, обложки, анимированный маскот |
| Надёжность | Автозапуск, журнал восстановления, кэширование |
| RC 1 | Установщик, откат, интеграция Chromium, регрессионные тесты |
| Публикация | Модульная структура кода, интерактивная презентация и ролик |

[Все этапы разработки](docs/development/milestones.md) · [CHANGELOG](CHANGELOG.md) · [Roadmap](ROADMAP.md)

<br>


## 07 / Сборка из исходников

Go 1.23 или новее, Windows и Node.js для браузерных тестов.

~~~powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
~~~

## 08 / Статус проекта

Независимый проект, не аффилированный со Spotify. Приложение работает на уровне системного звука. Сборка не подписана издателем. Автоматическое заглушение может противоречить правилам Spotify; предварительный релиз не означает соответствия этим правилам. Лицензия пока не утверждена. Подробнее: [условия](docs/distribution.md), [безопасность](SECURITY.md), [открытые задачи](ROADMAP.md).
