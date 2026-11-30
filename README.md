<div align="center">

[![AdShh — More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

### Музыка продолжается. Рекламный шум затихает.

AdShh — компактный аудиоассистент для Windows.<br>
Автоматическое заглушение рекламных пауз и удобное управление музыкой.

<br>

**[Скачать AdShh](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip)** &nbsp; · &nbsp; **[Интерактивная демонстрация](https://klavinws-star.github.io/AdShh/)**

<sub>2.0 RC 1 &nbsp; / &nbsp; Windows x64 &nbsp; / &nbsp; 5,7 МБ &nbsp; / &nbsp; Preview</sub>

[English](README.en.md) &nbsp; · &nbsp; [История разработки](docs/development/milestones.md) &nbsp; · &nbsp; [Архитектура](docs/architecture/overview.md)

</div>

<br>

## 01 / AdShh в действии

[![Видеопрезентация AdShh](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

<div align="center">

**[▶ Смотреть ролик со звуком](https://klavinws-star.github.io/AdShh/#product-film)**

<sub>45 секунд · интерфейс, заглушение, настройки и медиаконтроль</sub>

</div>

<br>


## 02 / Всё необходимое — в одном окне

<table>
<tr>
<td width="37%" align="center"><img src="docs/media/desktop-idle.png" width="290" alt="Интерфейс AdShh RC 1"></td>
<td width="63%">
<h3>Тишина без лишних действий</h3>
<p>AdShh работает в фоне и управляет системным звуком, не пропуская рекламу.</p>
<p><strong>Автозаглушение</strong><br>Звук возвращается автоматически после рекламной паузы.</p>
<p><strong>Медиаконтроль</strong><br>Треки, обложки и воспроизведение в компактной панели.</p>
<p><strong>Персонализация</strong><br>Настройки, автозапуск, статистика и живой маскот.</p>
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

## 04 / Под капотом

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
| cmd/adshh | Приложение, UI и Windows-адаптеры |
| internal/audio | Логика аудиосессий |
| internal/artwork | Декодирование обложек и ограничения размеров |
| internal/recovery | Журнал и безопасное восстановление аудиосессий |
| internal/storage | Атомарная запись и фоновое сохранение |
| browser-extension | Расширение Chromium |
| installer | Установка, обновление и откат |
| scripts | Проверки для разработчика |
| docs | Архитектура и этапы |



## 05 / Надёжность и тестирование

208 Go-тестов и подтестов, 12 браузерных тестов, 10 проверок обновлений прошли локально. На ранней сборке RC 1 проверены установка, удаление, повторная установка и локальная связь Chrome. Опубликованная сборка прошла тесты и проверку пакета; отдельная повторная установка ещё не проведена. [Шаблон GitHub Actions](docs/ci/build.yml) подготовлен; удалённый CI пока не активирован из-за отсутствия разрешения workflow.

## 06 / От идеи до RC 1

От первого прототипа и нативной панели до модульного аудиодвижка, восстановления сессий, браузерного расширения и установщика. [Хронология версий](CHANGELOG.md) · [Ключевые этапы](docs/development/milestones.md)

## 07 / Сборка из исходников

~~~powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
~~~

## 08 / Статус проекта

Независимый проект, не аффилированный со Spotify. Приложение работает на уровне системного звука. Сборка не подписана издателем. Автоматическое заглушение может противоречить правилам Spotify; предварительный релиз не означает соответствия этим правилам. Лицензия пока не утверждена. См. [условия](docs/distribution.md) и [безопасность](SECURITY.md).

