package main

import "sync/atomic"

var language atomic.Value

func initLanguage() {
	lang, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call()
	if lang&0x3ff == 0x19 {
		language.Store("ru")
	} else {
		language.Store("en")
	}
}
func tr(s string) string {
	if language.Load() == "ru" {
		return s
	}
	if v, ok := translations[s]; ok {
		return v
	}
	return s
}

var translations = map[string]string{
	"Проверять обновления автоматически":                                                                             "Automatic update checks",
	"Доступно обновление AdShh %s. Откройте меню и выберите проверку обновлений.":                                    "AdShh %s is available. Open the menu and choose Check for updates.",
	"Проверить обновления":                                                                                           "Check for updates",
	"Не удалось проверить обновления. Попробуйте позже.":                                                             "Unable to check for updates. Please try again later.",
	"Доступна версия %s. Сейчас установлена %s.\n\nОткрыть официальный релиз GitHub? Установка выполняется вручную.": "Version %s is available. You have %s.\n\nOpen the official GitHub release? Installation is manual.",
	"Установлена актуальная версия AdShh (%s).":                                                                      "You have the latest version of AdShh (%s).",
	externalMuteStatus: "Spotify muted in Windows",
	"Статистика":       "Statistics", "Сегодня": "Today", "Последние 7 дней": "Last 7 days", "Последние 30 дней": "Last 30 days", "За всё время": "Lifetime", "История по дням начинается с Beta 31. Старые итоги сохранены.": "Daily history starts in Beta 31. Legacy totals are preserved.", "Восстановление звука": "Audio recovery", "Отключить защиту и восстановить звук в ранее заглушённых AdShh аудиосессиях?": "Disable protection and restore sound in sessions previously muted by AdShh?",
	"Нажмите + в Spotify": "Click + in Spotify", "Лайк не подтверждён": "Like not confirmed",
	"Добавляем трек…": "Saving track…", "В любимых треках": "In Liked Songs", "Проверьте в Spotify": "Check Spotify", "Откройте окно Spotify": "Open Spotify window", "Не удалось добавить": "Could not save",
	"Анимация котика":       "Mascot animation",
	"Сигнал начала рекламы": "Ad start sound",
	"Перемотка недоступна":  "Seeking unavailable", "Spotify отклонил": "Spotify declined", "Ошибка перемотки": "Seek error", "Трек изменился": "Track changed",
	"Не удалось заглушить звук": "Could not mute audio", "Ошибка заглушения": "Mute error",
	"Звук":          "Sound",
	"Сейчас играет": "Now playing", "На паузе": "Paused", "Воспроизведение остановлено": "Playback stopped",
	"Звук Spotify выключен": "Spotify is muted", "Настройки": "Settings", "Нет аудиосессии": "No audio session",
	"Тишина": "Silence", "вместо рекламы": "instead of ads", "Активно": "Active", "Выключено": "Off", "Ошибка аудио": "Audio error", "Заглушение рекламы": "Ad muting", "заглушено": "ads muted", "рекл. блоков": "ad blocks", "время тишины": "time muted", "Нет активного трека": "No active track", "Откройте Spotify": "Open Spotify",

	"Работает в фоне":   "Running in background",
	"Макс. время цикла": "Max processing cycle", "Ошибки заглушения": "Mute failures", "Ошибки восстановления": "Restore failures",
	"Режим совместимости может ошибочно заглушить музыку. Включить?": "Compatibility mode may mute music by mistake. Enable it?",
	"Ошибка сохранения настроек":                                     "Settings save error", "Ошибка графического модуля Windows: ": "Windows graphics error: ",
	"Ожидание Spotify": "Waiting for Spotify", "Ошибка аудио: перезапустите AdShh": "Audio error: restart AdShh", "Нет доступа к Windows Audio": "Windows Audio unavailable",
	"Защита выключена": "Protection off", "Spotify не запущен": "Spotify is not running", "Реклама заглушена": "Ad muted", "Восстанавливаем звук": "Restoring audio", "Музыка играет": "Music playing", "Слушаем Spotify": "Monitoring Spotify", "Реклама обнаружена": "Ad detected", "Нет аудиосессии Spotify": "No Spotify audio session",
	"Автозаглушение: выкл": "Auto-mute: off", "Автозаглушение: вкл": "Auto-mute: on", "Запуск с Windows": "Start with Windows", "Заглушено реклам: %d": "Ads muted: %d", "Рекламных блоков: %d": "Ad blocks: %d", "Открыть AdShh": "Open AdShh", "Отключить защиту и вернуть звук": "Disable and restore audio", "Диагностика": "Diagnostics", "Выход": "Exit", "Режим совместимости": "Compatibility mode",
	"Состояние": "Status", "Распознавание": "Detection", "Аудиосессий": "Audio sessions", "Без названий треков. Ctrl+C копирует отчёт.": "No track titles. Press Ctrl+C to copy the report.", "AdShh · Диагностика": "AdShh · Diagnostics", "AdShh · Обновление": "AdShh · Update",
	"AdShh уже запущен. Закрой предыдущую версию через значок возле часов Windows и запусти этот файл снова.": "AdShh is already running. Exit the previous version from the tray and try again.", "AdShh уже запущен. Закрой программу через значок возле часов, затем запусти её снова.": "AdShh is already running. Exit it from the tray and try again.", "Не удалось открыть приложение": "Could not open the application", "Не удалось получить блокировку запуска": "Could not acquire the instance lock",
	"Тишина вместо рекламы": "Silence instead of ads", "АКТИВНО": "ACTIVE", "Реклама автоматически останется без звука": "Ads are automatically muted", "ПАУЗА": "PAUSED", "Нажми переключатель, чтобы включить": "Use the switch to enable protection", "ОЖИДАНИЕ": "WAITING", "Ждём Spotify": "Waiting for Spotify", "Запусти Spotify — AdShh уже готов": "Open Spotify to get started", "ТИШИНА": "SILENCE", "Остальные приложения звучат как обычно": "Other apps keep playing normally", "Заглушено реклам": "Ads muted", "Время тишины": "Time muted", "Запускать с Windows": "Start with Windows", "Тихо работает после включения ПК": "Runs quietly after Windows starts", "AdShh работает в фоне": "AdShh runs in the background", "Заглушение приостановлено": "Auto-mute paused", "AdShh следит за звуком": "AdShh is monitoring audio", "Диагностика  ↗": "Diagnostics  ↗", "%d сек": "%d sec", "%d мин": "%d min", "%d ч %d мин": "%d h %d min", "%d д %d ч": "%d d %d h",
}
