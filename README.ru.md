<div align="center">

[English](README.md) · **Русский** · [Сайт](https://klavinws-star.github.io/AdShh/ru.html) · [Описание релиза](https://github.com/klavinws-star/AdShh/releases/tag/v2.1.0)


[![AdShh — More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/ru.html)

## Музыка продолжается. Рекламный шум затихает.

AdShh — компактный аудиоассистент для Windows.<br>
Автоматическое заглушение рекламных пауз и удобное управление музыкой.

<br>

<a href="https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/AdShh-Setup.exe"><img src="docs/media/action-download.svg" width="230" alt="Скачать AdShh Setup"></a> &nbsp; <a href="https://klavinws-star.github.io/AdShh/ru.html"><img src="docs/media/action-demo.svg" width="230" alt="Демонстрация"></a> &nbsp; <a href="docs/architecture/overview.md"><img src="docs/media/action-architecture.svg" width="230" alt="Архитектура"></a>

<sub>2.1 Стабильный релиз &nbsp; / &nbsp; Windows 11 x64 &nbsp; / &nbsp; Full + Lite &nbsp; / &nbsp; EXE</sub>


</div>

<br>

## 01 / В действии

[![Видеопрезентация AdShh](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/ru.html#product-film)

<div align="center">

**[▶ Смотреть ролик со звуком](https://klavinws-star.github.io/AdShh/ru.html#product-film)**

<sub>45 секунд · интерфейс, заглушение, настройки и медиаконтроль</sub>

</div>

<br>


## 02 / Одно окно. Больше возможностей.

![Интерфейс RC 1 и его возможности](docs/media/interface-guide.svg)

![Принцип заглушения и восстановления звука](docs/media/audio-flow.svg)

**Автозаглушение:** звук возвращается после рекламной паузы. **Медиаконтроль:** треки, обложки, воспроизведение. **Персонализация:** настройки, автозапуск и статистика. **Браузер:** самостоятельное расширение Chrome и Edge с тремя режимами интерфейса.

<sub>На скриншоте — приложение RC 1. Схема ниже демонстрирует принцип работы.</sub>

<br>

## 03 / AdShh Browser

**Тот же AdShh — прямо в Chrome и Edge.** Расширение работает самостоятельно, без обязательной установки Windows-приложения. Локальное заглушение рекламных пауз Spotify Web, анимированный маскот и управление музыкой при наличии поддерживаемых элементов плеера.

[![Три режима интерфейса AdShh Browser](docs/media/browser-showcase.svg)](browser-extension/README.md)

<a href="https://github.com/klavinws-star/AdShh/releases/download/browser-v0.5.0-preview/AdShh-Browser-0.5.0-preview.zip"><img src="docs/media/action-browser.svg" width="205" alt="Скачать расширение ZIP"></a> · [Инструкция](browser-extension/README.md) · [Страница релиза](https://github.com/klavinws-star/AdShh/releases/tag/browser-v0.5.0-preview)

Распакуйте ZIP, откройте `chrome://extensions` или `edge://extensions`, включите режим разработчика и загрузите распакованную папку.

<sub>Preview · демонстрационные данные трека на скриншотах · не опубликовано в Chrome Web Store.</sub>

<br>

## 04 / Установка

![Установщик AdShh 2.1](docs/media/setup-2.1-ru.png)

**[Скачать AdShh-Setup.exe](https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/AdShh-Setup.exe)**

1. Откройте скачанный EXE.
2. Выберите Full (плеер и обложки) или Lite (компактное меню в трее).
3. Настройте автозапуск, ярлык и запуск после установки.

Новое в 2.1: двуязычный установщик и опциональные уведомления об обновлениях. Установка обновлений остаётся ручной. Обе редакции используют общий аудиодвижок. Установка для текущего пользователя, без прав администратора.

[Результаты тестирования и ограничения 2.1](docs/development/2.1-preview.md) · [SHA-256](https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/SHA256SUMS.txt) · [Безопасность](SECURITY.md)

Пакет не подписан. Не отключайте защиту Windows.

## 05 / Архитектура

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



## 06 / Надёжность и тестирование

| Go | Браузер | Манифест обновлений |
| :---: | :---: | :---: |
| 5 пакетов прошли | 28 тестов прошли | 10 проверок прошли |

Владелец проекта подтвердил реальное заглушение рекламы в Full и Lite; Lite проверен на основной Windows и в Windows Sandbox. Чистая установка и удаление проверены на RC1. Финальная сборка 2.0 прошла smoke-тест установщика и автоматические проверки.

[Протокол и ограничения](docs/development/2.1-preview.md) · [История RC1](docs/development/rc1-acceptance.md) · [Шаблон CI](docs/ci/build.yml)

## 07 / От идеи до 2.0

![Этапы разработки по истории версий](docs/media/development-flow.svg)

| Этап | Результат |
| :--- | :--- |
| Прототип | Управление аудиосессиями Windows |
| Аудиодвижок | Распознавание пауз и подтверждение состояния звука |
| Atelier | Нативный интерфейс, обложки, анимированный маскот |
| Надёжность | Автозапуск, журнал восстановления, кэширование |
| RC 1 | Установщик, откат, интеграция Chromium, регрессионные тесты |
| 2.1 Stable | Двуязычный установщик, уведомления, 78 проверок жизненного цикла |
| 2.0 Stable | Full и Lite, единый EXE, ручные проверки рекламы |

[Все этапы разработки](docs/development/milestones.md) · [CHANGELOG](CHANGELOG.md) · [Roadmap](docs/development/roadmap.md)

<br>


## 08 / Сборка из исходников

Go 1.23 или новее, Windows и Node.js для браузерных тестов.

~~~powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
~~~

## 09 / Статус проекта

Независимый проект, не аффилированный со Spotify. Приложение работает на уровне системного звука. Сборка не подписана издателем. Автоматическое заглушение может противоречить правилам Spotify; стабильный релиз не означает соответствия этим правилам. Исходный код проекта распространяется по [лицензии MIT](LICENSE); права на сторонние материалы сохраняются за их правообладателями. Подробнее: [условия](docs/distribution.md), [безопасность](SECURITY.md), [открытые задачи](docs/development/roadmap.md).


[Code signing policy](docs/code-signing.md) · [Windows build workflow](.github/workflows/windows-build.yml)
