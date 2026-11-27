package apperrors

import "errors"

// Общие ошибки
var (
	ErrInvalidInput         = errors.New("неверные входные данные")
	ErrMissingRequiredField = errors.New("обязательное поле не заполнено")
	ErrInvalidID            = errors.New("неверный идентификатор")
	ErrResourceNotFound     = errors.New("ресурс не найден")
	ErrAccessDenied         = errors.New("доступ запрещён")
)

// Ошибки пользователей
var (
	ErrUserNotFound       = errors.New("пользователь не найден")
	ErrUserAlreadyExists  = errors.New("пользователь уже существует")
	ErrInvalidEmail       = errors.New("неверный email")
	ErrInvalidPassword    = errors.New("неверный пароль")
	ErrInvalidCredentials = errors.New("неверный email или пароль")
)

// Ошибки авторизации
var (
	ErrUnauthorized = errors.New("необходима авторизация")
	ErrForbidden    = errors.New("недостаточно прав")
	ErrTokenMissing = errors.New("токен отсутствует")
	ErrTokenInvalid = errors.New("недействительный токен")
	ErrTokenExpired = errors.New("срок действия токена истёк")
)

// Ошибки сайтов
var (
	ErrSiteNotFound      = errors.New("сайт не найден")
	ErrSiteAlreadyExists = errors.New("сайт уже существует")
	ErrSiteAccessDenied  = errors.New("нет доступа к этому сайту")
	ErrInvalidSiteURL    = errors.New("неверный URL сайта")
	ErrSiteLimitReached  = errors.New("достигнут лимит сайтов")

	ErrEmailAlreadyExists = errors.New("пользователь с таким email уже существует")
	ErrEmptySiteName      = errors.New("имя сайта не может быть пустым")
	ErrEmptySiteURL       = errors.New("URL сайта не может быть пустым")
)

// Ошибки проверки сайтов
var (
	ErrCheckResultNotFound  = errors.New("результат проверки не найден")
	ErrSiteCheckFailed      = errors.New("не удалось проверить сайт")
	ErrCheckTimeout         = errors.New("превышено время ожидания проверки")
	ErrUnsupportedURLScheme = errors.New("неподдерживаемая схема URL")
)

// Ошибки настроек мониторинга
var (
	ErrMonitoringSettingsNotFound = errors.New("настройки мониторинга не найдены")
	ErrInvalidMonitoringSettings  = errors.New("неверные настройки мониторинга")
)

// Ошибки уведомлений
var (
	ErrNotificationNotFound      = errors.New("уведомление не найдено")
	ErrNotificationAlreadyExists = errors.New("уведомление уже существует")
	ErrNotificationSendFailed    = errors.New("не удалось отправить уведомление")
)
