<div align="center">

[![AdShh — More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

## Музыка продолжается. Рекламный шум затихает.

AdShh — компактный аудиоассистент для Windows и браузеров Chrome / Edge.<br>
Автоматическое заглушение рекламных пауз и удобное управление музыкой.

<br>

<a href="https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip"><img src="docs/media/action-download.svg" width="230" alt="Скачать RC 1"></a> &nbsp; <a href="https://github.com/klavinws-star/AdShh/releases/download/browser-v0.5.0-preview/AdShh-Browser-0.5.0-preview.zip"><img src="docs/media/action-browser.svg" width="230" alt="Скачать расширение AdShh Browser"></a>

<a href="https://klavinws-star.github.io/AdShh/"><img src="docs/media/action-demo.svg" width="230" alt="Демонстрация"></a> &nbsp; <a href="docs/architecture/overview.md"><img src="docs/media/action-architecture.svg" width="230" alt="Архитектура"></a>

<sub>2.0 RC 1 &nbsp; / &nbsp; Windows 11 x64 (проверено) &nbsp; / &nbsp; 5,7 МБ &nbsp; / &nbsp; Preview</sub>

[English](README.en.md) &nbsp; · &nbsp; [История разработки](docs/development/milestones.md) &nbsp; · &nbsp; [Архитектура](docs/architecture/overview.md)

</div>

<br>

## AdShh Browser / 0.5 Preview

**Тот же AdShh — прямо в Chrome и Edge.** Расширение работает самостоятельно, без обязательной установки Windows-приложения. Локальное заглушение рекламных пауз Spotify Web, анимированный маскот и управление музыкой при наличии поддерживаемых элементов плеера.

<table>
<tr><th>Обычный</th><th>Компактный</th><th>Мини</th></tr>
<tr valign="top"><td align="center"><img src="docs/media/browser/full.png" width="220" alt="Обычный режим"></td><td align="center"><img src="docs/media/browser/compact.png" width="220" alt="Компактный режим"></td><td align="center"><img src="docs/media/browser/mini.png" width="165" alt="Мини-плеер"></td></tr>
<tr><td align="center">374 × 628 px</td><td align="center">374 × 516 px</td><td align="center">280 × 249 px</td></tr>
</table>

[**Скачать расширение ZIP**](https://github.com/klavinws-star/AdShh/releases/download/browser-v0.5.0-preview/AdShh-Browser-0.5.0-preview.zip) · [Инструкция](browser-extension/README.md) · [Страница релиза](https://github.com/klavinws-star/AdShh/releases/tag/browser-v0.5.0-preview)

Распакуйте ZIP, откройте `chrome://extensions` или `edge://extensions`, включите режим разработчика и загрузите распакованную папку.

<sub>Preview · демонстрационные данные трека на скриншотах · не опубликовано в Chrome Web Store.</sub>

<br>


## 01 / В действии

[![Видеопрезентация AdShh](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

<div align="center">

**[▶ Смотреть ролик со звуком](https://klavinws-star.github.io/AdShh/#product-film)**

<sub>45 секунд · интерфейс, заглушение, настройки и медиаконтроль</sub>

</div>

<br>


## 02 / Одно окно. Больше возможностей.

![Принцип заглушения и восстановления звука](docs/media/audio-flow.svg)

![Интерфейс RC 1 и его возможности](docs/media/interface-guide.svg)

**Автозаглушение:** звук возвращается после рекламной паузы. **Медиаконтроль:** треки, обложки, воспроизведение. **Персонализация:** настройки, автозапуск и статистика. **Браузер:** самостоятельное расширение Chrome и Edge с тремя режимами интерфейса.

<sub>На скриншоте — приложение RC 1. Верхняя карточка демонстрирует принцип работы.</sub>

<br>

## 03 / Установка

![Три шага установки](docs/media/install-guide.svg)

**[Скачать ZIP для Windows x64](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip)**

1. Распакуйте архив полностью.
2. Запустите `Setup.cmd`.
3. Следуйте инструкциям установщика.

<sub>Предварительная сборка без цифровой подписи. Не отключайте защиту Windows. [SHA-256](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-SHA256SUMS.txt) · [Безопасность](SECURITY.md)</sub>

<br>

## 04 / Архитектура

**Go · Win32 · Core Audio · COM · WinRT · PowerShell · JavaScript**

Нативная архитектура, отдельные модули аудиосессий, декодирования обложек, хранения данных и восстановления звука. Опциональное расширение Chromium, установщик с откатом, проверка подписанных пакетов.


![Нативный аудиодвижок и браузерная интеграция](docs/media/architecture-flow.svg)

[Подробное описание архитектуры](docs/architecture/overview.md)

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

![208 Go тестов и подтестов, 12 тестов Chromium, 10 проверок Update Trust](docs/media/test-results.svg)

Все перечисленные проверки пройдены локально. На ранней сборке RC 1 проверены установка, удаление, сохранение настроек и связь с Chrome. Опубликованная сборка прошла тесты и проверку пакета; отдельная повторная установка и измерение задержки на реальной рекламе ещё впереди.

[Отчёт RC 1](RC1-ACCEPTANCE.md) · [Шаблон CI](docs/ci/build.yml) (пока не активирован)

<br>

## 06 / От идеи до RC 1

![Этапы разработки по истории версий](docs/media/development-flow.svg)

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
