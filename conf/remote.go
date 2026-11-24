// nolint:gochecknoinits,lll
package conf

import (
	"reflect"

	"github.com/txix-open/isp-kit/log"
	"github.com/txix-open/isp-kit/rc/schema"
	"github.com/txix-open/jsonschema"
)

const (
	HeaderTokenProviderType = "HEADER"
	CookieTokenProviderType = "COOKIE"
)

func init() {
	schema.CustomGenerators.Register("logLevel", func(field reflect.StructField, t *jsonschema.Schema) {
		t.Type = "string"
		t.Enum = []any{"debug", "info", "warn", "error", "fatal"}
	})
}

type Remote struct {
	Http                            Http                         `schema:"Настройки HTTP"`
	Logging                         Logging                      `schema:"Настройки логирования"`
	Caching                         Caching                      `schema:"Настройки кеширования"`
	DailyLimits                     []DailyLimit                 `schema:"Настройки суточных ограничений,сбрасываются раз в сутки в 00:00"`
	Throttling                      []Throttling                 `schema:"Настройки пропускной способности"`
	EnableClientRequestIdForwarding bool                         `schema:"Включить проброс requestId из заголовка запроса"`
	ForwardReqIdClientSettings      []ForwardReqIdClientSettings `schema:"Настройки проброcа requestId для приложений"`
	CustomAuth                      CustomAuth                   `schema:"Настройка кастомной аутентификации/авторизации"`
	ResponseContentTypeSettings     []ResponseContentTypeSetting `schema:"Настройки Content-Type ответов"`
}

type ForwardReqIdClientSettings struct {
	ApplicationId    int  `schema:"Идентификатор приложения"`
	ForwardRequestId bool `schema:"Включить проброс requestId из заголовка запроса"`
}

type Http struct {
	MaxRequestBodySizeInMb int64 `validate:"required" schema:"Максимальная длинна тела запроса,в мегабайтах"`
	ProxyTimeoutInSec      int   `validate:"required" schema:"Таймаут на проксирование,в секундах"`
}

type Logging struct {
	LogLevel                        log.Level `schemaGen:"logLevel" schema:"Уровень логирования,логирование запросов осуществляется на уровне debug"`
	RequestLogEnable                bool      `schema:"Включить логирование запросов"`
	BodyLogEnable                   bool      `schema:"Включить логирование тел запросов и ответов,должно быть включено логирование запросов"`
	SkipBodyLoggingEndpointPrefixes []string  `schema:"Выключить логирование тел запросов и ответов для путей имеющих префикс из списка,'/' в начале игнорируется"`
	EnableForceUnescapingUnicode    bool      `schema:"Включить перевод тел запроса из unicode в utf-8, должно быть включено логирование тел запросов и ответов"`
	SkipLoggingPathPrefixes         []string  `schema:"Полностью не логировать запросы к путям с префиксом из списка (сырой path, query не учитывается, '/' в начале игнорируется). Применяется к логу запросов, предупреждению о неизвестном эндпоинте и логу незнакомых locations"`
}

type Caching struct {
	AuthenticationDataInSec int `validate:"required" schema:"Время кеширования данных аутентификации,в секундах"`
	AuthorizationDataInSec  int `validate:"required" schema:"Время кеширования данных авторизации,в секундах"`
}

type DailyLimit struct {
	ApplicationId  int   `validate:"required" schema:"ID приложения"`
	RequestsPerDay int64 `validate:"required" schema:"Запросов в сутки"`
}

type Throttling struct {
	ApplicationId      int `validate:"required" schema:"ID приложения"`
	RequestsPerSeconds int `validate:"required,min=1,max=1000" schema:"Запросов в секунду,не конфликтует с суточными ограничениями, алгоритм не работает на значениях больше 1000"`
}

type CustomAuth struct {
	TokenProviders   []TokenProvider   `schema:"Настройки получения токена из запроса"`
	UserAuthSettings []UserAuthSetting `schema:"Настройка пользовательской аутентификации/авторизации"`
}

type AuthProvider struct {
	Name       string `schema:"Название настройки аутентификации/авторизации,должно быть уникальным" validate:"required"`
	ModuleName string `schema:"Название модуля,реализующего аутентификацию/авторизацию" validate:"required"`
}

type TokenProvider struct {
	Name           string               `schema:"Название метода получения токена из запроса,должно быть уникальным" validate:"required"`
	Type           string               `schema:"Тип метода получения токена,один из: HEADER COOKIE" validate:"required,oneof=HEADER COOKIE"`
	HeaderProvider *HeaderTokenProvider `schema:"Настройки для получения токена из заголовка"`
	CookieProvider *CookieTokenProvider `schema:"Настройки для получения токена из cookie"`
}

type HeaderTokenProvider struct {
	HeaderName string `schema:"Название заголовка,из которого берётся токен" validate:"required"`
}

type CookieTokenProvider struct {
	CookieName string `schema:"Название cookie,из которого берётся токен" validate:"required"`
	Validate   bool   `schema:"Проверить валидность cookie"`
}

type UserAuthSetting struct {
	ModuleNameList       []string `schema:"Название модулей,для которых настраивается аутентификация/авторизация,название модулей должно быть уникальным" validate:"required"`
	TokenProviders       []string `schema:"Список названий методов получения токена из запроса,используется первый провайдер, вернувший токен"`
	AuthenticateEndpoint string   `schema:"Endpoint для аутентификации пользователя,вызывается через isp-router-service" validate:"required"`
	AuthorizeEndpoint    string   `schema:"Endpoint для проверки прав пользователя,вызывается через isp-router-service" validate:"required"`
	CacheDataInSec       int      `schema:"Время кеширования данных аутентификации/авторизации пользователя,отключен при значениях <=0,в секундах"`
	SkipAppAuth          bool     `schema:"Пропустить аутентификацию и авторизацию приложения"`
}

type ResponseContentTypeSetting struct {
	ApplicationId      int  `validate:"required" schema:"ID приложения"`
	AddJsonUtf8Charset bool `schema:"Добавлять charset=utf-8 в Content-Type ответа: application/json для locations с protocol=http"`
}
