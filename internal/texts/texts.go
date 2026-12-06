// Package texts collects user-facing messages and labels.
// Fmt marks printf formats, Ask marks input prompts, and Button names menu actions.
package texts

// Common replies.
const (
	StartFmt        = "Привет, %s!"
	AdminClaimedFmt = "Привет, %s! Ты назначен админом бота."
	Done            = "Готово!"

	CancelDoneFmt = "Команда /%s отменена."
	CancelNothing = "Нет текущих команд."

	TextRequired     = "Ты должен ответить текстом!"
	PrivateOnly      = "Эта команда доступна только в личке."
	NoAccess         = "Нет доступа."
	AlreadyProcessed = "Уже обработано."
	ChatNotFound     = "Чат не найден."
	UnknownNameFmt   = "ID %d"

	HTMLFallback = "Не удалось разобрать разметку, отправляю как есть:"
	// ErrorPrefix marks the error DM sent to the maintainer.
	ErrorPrefix = "⚠️ "
)

// Shared menu labels.
const (
	SettingsTitle = "Настройки:"
	// ActiveMark prefixes the selected menu option.
	ActiveMark = "✓ "

	ButtonBack   = "Назад"
	ButtonClose  = "Закрыть"
	ButtonCancel = "Отмена"
	ButtonReset  = "Сбросить"
	ButtonAdd    = "Добавить"
	ButtonDelete = "Удалить"

	ButtonPrevious = "←"
	ButtonNext     = "→"
)

// Command descriptions in /help order.
const (
	DescNumbersToLetters = "цифры в буквы"
	DescLettersToNumbers = "буквы в цифры"
	DescIntersection     = "пересечение"
	DescMorse            = "морзе"
	DescAnagram          = "анаграмма"
	DescMask             = "слова по маске"
	DescLink             = "ссылка"
	DescQuestion         = "задание"
	DescRating           = "рейтинг"
	DescCancel           = "отменить текущую команду"
	DescHelp             = "помощь"
)

// Utility commands.
const (
	NumbersAsk      = "Какие числа хочешь перевести?"
	NumbersRequired = "Ты должен ввести цифры!"

	LettersAsk      = "Какие буквы хочешь перевести?"
	LettersRequired = "Ты должен ввести буквы!"

	IntersectionAsk      = "Какие слова хочешь пересечь?"
	IntersectionRequired = "Ты должен ввести слова!"
	IntersectionTooFew   = "Ты должен ввести хотя бы 2 слова!"
	IntersectionEmpty    = "По введенным словам нет пересечений 😔"

	MorseAsk      = "Какую морзянку хочешь перевести?"
	MorseRequired = "Ты должен ввести морзянку!"

	AnagramAsk         = "Из каких букв хочешь получить анаграмму?"
	AnagramOnlyLetters = "Символы, кроме букв, запрещены!"
	AnagramNotFound    = "Из введённых букв анаграмма не найдена 😔"
	AnagramUnavailable = "Не могу получить анаграммы."

	MaskAsk         = "По какой маске хочешь получить слова?"
	MaskRequired    = "Ты должен ввести маску!"
	MaskOnlyLetters = "Символы, кроме букв, «-» и «_», запрещены!"
	MaskNotFound    = "По введенной маске слова не найдены 😔"

	CoordinatesAsk      = "Кидай местоположение."
	CoordinatesRequired = "Ты должен скинуть местоположение!\n/cancel - отменить текущую команду."

	AvatarUsage = "Надо так - /avatar <цвета_фона> <цвет_текста> <[имена]>"
	AvatarAsk   = "Какие параметры? (<цвета_фона> <цвет_текста> <[имена]>)"
)

// Game commands and level updates.
const (
	GameNotRunning  = "Нет активной игры."
	GameCannotStart = "Не могу получить сессию."
	GameOver        = "Игра окончена."

	EngineLoadFailed      = "Не могу загрузить движок."
	EngineTimeout         = "Движок не отвечает."
	EngineUnknownResponse = "Не понимаю ответ движка."

	QuestionEmpty = "Задания нет."
	NotesHeader   = "Примечания к заданию:"

	RatingEmpty   = "Рейтинга пока нет."
	RatingCleared = "Рейтинг очищен."

	RestrictOn  = "Приём кодов приостановлен."
	RestrictOff = "Приём кодов возобновлён."

	BruteForceOn  = "Режим перебора активирован."
	BruteForceOff = "Режим перебора отключен."

	PinLevelAsk      = "Какой номер уровня?"
	PinLevelRequired = "Ты должен ввести номер уровня!"

	WaitingForLevel = "Жду появления уровня."
	LevelUp         = "АП!"
	TaskChanged     = "Задание изменилось."
	HintNoticeFmt   = "Подсказка %d."
	LevelGone       = "Уровня больше нет."

	ButtonAllowCodes = "Разрешить ввод кодов"
	ButtonStopGame   = "Завершить игру"
)

// Callback actions for game controls in updater messages.
const (
	CallbackAllowCodes = "res:off"
	CallbackStopGame   = "gm:stop"
)

// Level board and navigation.
const (
	BoardEmpty   = "Информации нет."
	BoardExpired = "Доска устарела. Отправь ? ещё раз."
	// SectorCodeEntered marks a code the team has already taken.
	SectorCodeEntered = "ok"

	ButtonShowLevel  = "Показать задание уровня"
	ButtonAllSectors = "Все сектора"
)

// Encounter bonuses and Dozor spoilers.
const (
	BonusesTitle        = "Бонусы"
	ButtonBackToBonuses = "К списку бонусов"
	BonusesEmpty        = "На уровне нет бонусов."
	BonusLabelFmt       = "Бонус %d"
	BonusNamedLabelFmt  = "Бонус \"%s\""
	BonusExpired        = "Время вышло."
	BonusUpcoming       = "Пока недоступен."
	BonusOpenedFmt      = "%s - АП!"
	BonusBatchFmt       = "Бонусы - АП! (%d)"

	SpoilersTitle        = "Спойлеры"
	ButtonBackToSpoilers = "К списку спойлеров"
	SpoilersEmpty        = "На уровне нет спойлеров."
	SpoilerLabelFmt      = "Спойлер %d"
	SpoilerClosed        = "Чтобы открыть спойлер, введи &код."
	SpoilerOpenedFmt     = "Спойлер %d - АП!"
	SpoilerBatchFmt      = "Спойлеры - АП! (%d)"
)

// Encounter game status, level details and answer results.
const (
	EncounterStormUnsupported  = "Штурм не поддерживается."
	EncounterNoApplication     = "Заявка на игру еще не подана."
	EncounterAdmissionPending  = "Команда еще не допущена к игре."
	EncounterNoTeam            = "Игрок не состоит в команде."
	EncounterPlayerInactive    = "Игрок не активен в команде."
	EncounterTeamLimitExceeded = "Превышен лимит участников команды."
	EncounterNotStarted        = "Игра еще не началась."
	EncounterNoLevels          = "В игре еще нет уровней."
	EncounterLevelChanged      = "Уровень сменился."
	EncounterFinished          = "Игра закончена."

	EncounterLevelFmt         = "Уровень %d"
	EncounterSectors          = "Сектора"
	EncounterOrganizerMessage = "Сообщение организатора."
	EncounterAttemptLimitFmt  = "Лимит попыток: %d за %d сек. (%s)."
	EncounterLimitPlayer      = "игрок"
	EncounterLimitTeam        = "команда"

	EncounterExplicitCodeRequired = "⚠️ На уровне лимит попыток. Используй !код или .код."
	EncounterCodeAccepted         = "✅ Код принят."
	EncounterCodeRejected         = "❌ Код не принят."
	EncounterCodeAlreadyAccepted  = "⚠️ Код уже принят."
	EncounterTimeout              = "⏳ Таймаут."
	EncounterResultUnknown        = "❔ Результат неизвестен."
)

// Engine names in the order shown in game settings.
const (
	EngineEncounter      = "Encounter"
	EngineLite           = "Dozor Lite"
	EngineClassic        = "Dozor Classic"
	EngineLitePrequel    = "Dozor Lite Prequel"
	EngineClassicPrequel = "Dozor Classic Prequel"
)

// Game settings. Each field label is followed by its picker title or input prompt.
const (
	GameConfigEngineFmt   = "Движок: %s"
	GameConfigEngineTitle = "Движок:"

	GameConfigDomainFmt   = "Домен: %s"
	GameConfigDomainAsk   = "Ссылка на игру или домен"
	GameConfigGameIDFmt   = "Номер игры: %s"
	GameConfigGameIDAsk   = "Номер игры:"
	GameConfigLoginFmt    = "Логин: %s"
	GameConfigLoginAsk    = "Логин:"
	GameConfigPasswordFmt = "Пароль: %s"
	GameConfigPasswordAsk = "Пароль:"

	GameConfigCityFmt   = "Город: %s"
	GameConfigCityAsk   = "Город:"
	GameConfigPINFmt    = "Пинка: %s"
	GameConfigPINAsk    = "Пинка:"
	GameConfigLeagueFmt = "Лига: %s"
	GameConfigLeagueAsk = "Лига:"

	GameConfigFormatsFmt          = "Форматы кода: %s"
	GameConfigSubscribersCountFmt = "Подписчики: %d"
	GameSubscribersCountFmt       = "Подписчики игры: %d"
)

// Code format picker.
const (
	FormatsTitle = "Форматы кода:"

	PresetManualOnly    = "Только ручной ввод"
	PresetDigitsOnly    = "Только цифры"
	PresetWordNumber    = "Слово + число"
	PresetDR            = "DR"
	PresetDRMoscow      = "DR Москва"
	ButtonCustomFormats = "Ввести вручную"

	FormatsCustomAsk = "Введи форматы: группы через запятую, синонимы через =, первый вариант уходит в движок. Например: dr=др=--, rd=рд. Для любого слова с цифрами в конце укажи отдельную группу слово123."
	FormatsInvalid   = "Не понял. Пример: dr=др=--, rd=рд"
)

// Subscriptions.
const (
	SubscribersTitle     = "Подписчики:"
	GameSubscribersTitle = "Подписчики текущей игры:"
	SubscriptionTitleFmt = "%s\n\nЧто получает этот чат:"

	ButtonAllUpdates  = "Всё"
	ButtonEventsOnly  = "Только события"
	ButtonUnsubscribe = "Отписать"

	SubscriptionSummaryAll    = "всё"
	SubscriptionSummaryEvents = "события"
)

// Permissions and the administrator's copy of each request.
const (
	PermissionNeededFmt  = "Для использования команды /%s в этом чате нужно разрешение. /permission - сделать запрос."
	PermissionPendingFmt = "Для использования команды /%s в этом чате нужно разрешение. Вы уже сделали запрос, ожидайте решения."
	PermissionForbidden  = "Вам запрещено мной пользоваться!"
	PermissionGranted    = "Разрешение получено 😍"

	PermissionStatusRequested = "Текущий статус - запрошено."
	PermissionStatusAllowed   = "Текущий статус - разрешено."
	PermissionStatusForbidden = "Текущий статус - запрещено."
	PermissionRequestSent     = "Запрос сделан, ожидайте решения."

	PermissionRequestTitleFmt = "Запрос для @%s:\n"
	PermissionRequestTypeFmt  = "type: %s"
	PermissionRequestFieldFmt = "\n%s: %s"
	PermissionFieldTitle      = "title"
	PermissionFieldUsername   = "username"
	PermissionFieldFirstName  = "first_name"
	PermissionFieldLastName   = "last_name"
	PermissionRequestIDFmt    = "\nid: %d"

	ButtonAllow             = "✅ Разрешить"
	ButtonForbid            = "🚫 Запретить"
	PermissionAllowedMark   = "Разрешено ✅"
	PermissionForbiddenMark = "Запрещено 🚫"

	PermissionSummaryRequested = "запрошено"
	PermissionSummaryForbidden = "запрещено"
)

// Chat management.
const (
	ChatsTitle      = "Выберите чат"
	ChatsActionsFmt = "%s | %d\n\nТип: %s\nСтатус: %s\n\nВыберите действие"
	ChatsDeleted    = "Чат удален"
	ChatsClosed     = "Настройка чатов завершена"

	ChatIDAsk    = "Какой chat id?"
	WriteTextAsk = "Что отправить?"
	LeftChatFmt  = "Я покинул %s (%d)."
)

// Bot settings.
const (
	ManagersCountFmt = "Менеджеры: %d"
	ManagersTitle    = "Менеджеры:"
	PickUserAsk      = "Выберите пользователя:"
	ButtonPickUser   = "Выбрать пользователя"

	MapServiceFmt   = "Карты для координат: %s"
	MapServiceTitle = "Карты для координат:"
	MapYandex       = "Яндекс.Карты"
	MapGoogle       = "Google Maps"
	MapTwoGIS       = "2ГИС"
	MapOSM          = "OpenStreetMap"

	LeaveModeFmt = "Режим выхода: %s"
	LeaveModeOn  = "включен"
	LeaveModeOff = "выключен"
)

// Command-line help.
const (
	FlagConfig  = "path to the config file"
	FlagToken   = "bot token; creates the config non-interactively"
	FlagAdminID = "admin user id override"
	FlagDebug   = "dump raw engine payloads on parse errors"
	FlagVersion = "print version and exit"
)

// First-run console wizard.
const (
	WizardNoConfig        = "Файл конфигурации не найден - настроим бота."
	WizardCreateBot       = "Создайте бота у @BotFather в Telegram и получите токен."
	WizardTokenAsk        = "Вставьте токен бота: "
	WizardNoToken         = "не введен токен"
	WizardInvalidTokenFmt = "Токен не подошел (%v), попробуйте еще раз.\n"
	WizardNoValidToken    = "не введен рабочий токен"
	WizardSetupErrorFmt   = "не удалось настроить бота (для запуска с токеном используйте --token): %w"
	WizardSavedFmt        = "Готово, это @%s. Конфигурация сохранена в %s.\n"
	WizardClaimAdmin      = "Теперь отправьте боту /start - первый написавший станет админом.\n\n"
)

// TopAll is the fixed reply to /top. The other Easter eggs pick a phrase at random.
const TopAll = "Все топ!"

var (
	MaxwellPhrases = []string{
		"Внутри тебя не будет пустоты, если ты шаурма",
		"Не имей 100 рублей, а имей 100 рецептов шаурмы",
		"Не откладывай на завтра ту шаурму, которую можно съесть сегодня",
		"Сколько волка шаурмой не корми, он все равно в лес смотрит",
		"А Васька слушает да ест (шаурму)",
		"В гостях хорошо, а в шаурмечной лучше",
		"Век живи, век шаурму ешь",
		"Ты на кого тут шаурму крошишь?",
		"Шаурмей, шаурмей - кто успел, тот и съел",
		"Шаурма всему голова",
		"Шаурма человека кормит, а дозор портит",
		"Шаурма человеку друг",
		"Шаурме - время, дозору - час",
		"Язык до шаурмячной доведет",
		"Голод не шаурма, вообще только шаурма - шаурма",
		"На чужую шаурму рот не разевай",
		"Готовь сани летом, а ингредиенты для шаурмы - постоянно",
		"Съел свою шаурму - помоги соседу",
		"Глаза боятся, а руки готовят шаурму",
		"Любишь жрать, люби и шаурму готовить",
		"Под лежачую шаурму соус не течет",
		"2 шаурмы - пара",
		"Шаурма не волк - в лес не убежит",
		"Глаза боятся, а руки шаурму делают",
		"После поедания шаурмы грязными кулаками не машут",
		"В чужую шаурмячную со своей шаурмой не ходят",
		"Семь раз съешь - один закажи",
	}

	RomkaPhrases = []string{
		"Укропчика не желаете?",
		"Развооорооот..",
		"А метку «DR не светить» тоже снимать?",
		"Привет, хе-хе:)",
		"Здорова, ёптыть!",
		"ПЕРВЫЙ КОД ЗА ИГРУ!",
		"Причина остановки? Не выходи из машины!",
		"Через изоплит быстрее! Я по Яндексу пробил..",
		"По-брааатски, включи бутырку!",
	}
)
