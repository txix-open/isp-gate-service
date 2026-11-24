### v5.13.0
* добавлена проверка пользовательских прав на эндпоинте: гейт вызывает `authorizeEndpoint` модуля из `userAuthSettings` и возвращает 403, если пользователь не имеет права, объявленного в дескрипторе эндпоинта; положительные результаты кэшируются на `caching.authorizationDataInSec`
* добавлена очистка хедеров, совпадающих с хедерами пришедшими в `UserAuthData.ExtraHeaders`, перед добавлением
### v5.12.1
* добавлен отдельный параметр для взаимодейтсив с `*-admin-service` по протоколу `HTTP` или `GRPC`
### v5.12.0
* взаимодействие с `isp-admin-service` переведено с gRPC на HTTP
### v5.11.6
* Логирование запросов на незнакомые locations — `warn` `request to unknown location` при включённом `logging.requestLogEnable`
* Добавлена настройка `logging.skipLoggingPathPrefixes` — полное отключение логирования запросов для путей с префиксом из списка (лог запросов, `warn` об неизвестном эндпоинте, лог незнакомых locations)
* Исправлено `logging.skipBodyLoggingEndpointPrefixes`: значения с ведущим `/` теперь работают и для локаций без `SkipAuth`
### v5.11.5
* Обновлена версия go до версии 1.27
* Обновлены правила для linter
* Обновлены зависимости
### v5.11.4
* добавлена возможность через переменную окружения `adminServiceName` переопределить название сервиса `msp-admin-service`
### v5.11.3
* добавлена настройка для преопределения content-type в ответе с `application/json` на `application/json; charset=utf-8` для конкретных приложений
### v5.11.2
* обновлены зависимости
### v5.11.1
* Обновлен isp-kit
### v5.11.0
* Добавлена поддержка нескольких `tokenProvider` для `customAuth.userAuthSettings`: используется первый провайдер, вернувший токен
### v5.10.2
* Убрано дублирование поля `requestId` при логгировании
### v5.10.1
* Изменен нейминг настройки `customAuth.userAuthSettings.authenticateMethodPath` на `customAuth.userAuthSettings.authenticateEndpoint`
### v5.10.0
* Добавлена конфигурируемая аутентификация/авторизация пользователя
### v5.9.3
* Исправлена опечатка при вызове `strings.TrimPrefix`
### v5.9.2
* При проверке `logging.skipBodyLoggingEndpointPrefixes` игнорируется `/` в начале, путь для проверки берётся из `pathSchema`, если `pathSchema` пустая, берётся вызываемый `endpoint`
* В логе `log request` из значения в поле `endpoint` удаляется `/` в начале, путь берётся из `pathSchema`, если `pathSchema` пустая, берётся вызываемый `endpoint`
### v5.9.1
* Добавлен `warn` лог на неизвестный endpoint
### v5.9.0
* Теперь в зависимоси от `StatusCode` выводится соотвествующий уровень логирования: 400 -> warn, 500 -> error
* Исправлен порядок мидлварей, для корректного проброса `requestId`
### v5.8.1
* Обновлены зависимости
### v5.8.0
* Изменён resolve для endpoint'ов, теперь используется `lookup` у `github.com/julienschmidt/httprouter`
* Добавлен http метод в запрос авторизации (`system/secure/authorize`)
### v5.7.0
* Добавлено лог поле `applicationName` в логи `log request` и `bypassing unauthorized request because it has admin privilege`
### v5.6.2
* Обновлено заполнение заголовка `x-application-name` для поддержки кириллических символов
### v5.6.1
* Добавлен проброс заголовка `x-application-name`
### v5.6.0
* Добавлена поддержка метрик для http запросов
### v5.5.1
* повышен приоритет `x-application-token` над basic-auth, при поиске в запросе токена приложения
### v5.5.0
* Добавлена поддержка basic-auth, где `username` - название приложения, `password` - токен приложения
### v5.4.1
* Оптимизация очистки тела запроса от экранирования unicode символов для корректного логирования
### v5.4.0
* Добавлена настройка `forwardReqIdClientSettings` для разрешения прокидывания `requestId` определённым приложениям по их идентификаторам (`requestId` клиента прокидывается если в `forwardReqIdClientSettings` для приложения включено прокидывание или включен глобальный флаг `enableClientRequestIdForwarding`)
* Обновлена версия go до 1.25
### v5.3.0
* обновлены зависимости
### v5.2.10
* добавлен контекст ошибки для grpc
### v5.2.9
* взаимодействие напрямую с `redis` заменено на взаимодействие с `isp-lock-service`
### v5.2.8
* добавлена обработка эндпоинта в двух форматах: с `/` в начале и без
* обновлены зависимости
### v5.2.7
* добавлен `Dockerfile` и скрипт для сборки и публикации образа в `GitHub Contaier Registry`
* обновлены зависимости
### v5.2.6
* исправлен баг с отсутствием проверки разрешенных действий
### v5.2.5
* добавлено новое поле `enableForceUnescapingUnicode` в конфигурации для очистки тела запроса от экранирования unicode символов при логирование
* реализована поддержка очистки тела запроса от экранирования unicode символов для корректного логирования
* обновлены зависимости
### v5.2.4
* обновлены зависимости
### v5.2.3
* добавлен заголовок `X-Request-Id` в ответ при проксировании grpc
* обновлены зависимости
* обновлена версия go до 1.24
### v5.2.1
* добавлен параметр для настройки проброса `requestId` из заголовка запроса
* добавлено логирование содержимого заголовка `requestId` из заголовка запроса (поле `clientRequestId`)
* обновлены зависимости
* обновлена версия go до 1.23
### v5.2.0
* изменён формат логов с `snake_case` на `camelCase`
### v5.1.1
* добавлен параметр `withPrefix` в локальном конфиге для `location`, чтобы не обрезать  путь при проксировании запроса
### v5.1.0
* обновлены зависимости (увеличены лимиты по семплированию логов, добавлена возможность конфигурировать семплирование)
### v5.0.0
* добавлена авторизация ендпоинтов администратора
### v4.3.0 
* обновлены зависимости
### v4.2.1
* исправлено поведение `skipBodyLoggingEndpointPrefixes`
### v4.2.0
* новый параметр в remote_config: `skipBodyLoggingEndpointPrefixes`. Массив re. Если они есть в пути, то запрос не будет логироваться
### v4.1.2
* исправлена опция логирования тела запроса (при настройке ws могла отключаться)
### v4.1.1
* исправлена маршрутизация запросов
### v4.1.0
* обновлены зависимости
* добавлена поддержка проксирования WebSocket `ws` 
### v4.0.0
* реализована аутентификация токена администратора через msp-admin-service
### v3.0.3
* исправлено тело ответа grpc ошибок валидации
* обновлены зависимости
### v3.0.2
* добавлен charset=utf-8 в заголовок ответа для grpc
### v3.0.1
* исправлено проксирование http с GET параметрами
* исправлено логирование пути при проксировании HTTP
### v3.0.0
* реализация новой схемы аутентификации/авторизации
### v2.8.3
* use isp-kit logger instead local logger
* use log string instead log any (common log type)
* add replace grpc (isp-lib and isp-kit conflict)
### v2.8.2
* add file rotation
### v2.8.1
* add xml format support for new logger
### v2.8.0
* add new logger
* remove journal
* add identities to requests log
### v2.7.6
* updated dependencies
* migrated to common local config
### v2.7.5
* updated dependencies
### v2.7.4
* updated isp-lib
* updated isp-lib-test
### v2.7.3
* updated isp-lib
* updated isp-event-lib
## 2.7.2
* fix accounting
## 2.7.1
* fix default local config
## 2.7.0
* add support Redis Sentinel
* update grpc client
* code cleanup
## 2.6.3
* fix search from locations
* fix proxying URI in http and ws
## 2.6.2
* fix panic if journal enable and error logging
* add content-type, content-length header to response
* close journal
* journal module is not more required
* add missing journaling
## 2.6.0
* migrate to go mod
## 2.5.4
* fix auth cache
## 2.5.3
* fix grpc multipart error response
## 2.5.2
* fix init http
## 2.5.1
* fix code response when doesn't match user id
* fix config reload
## 2.5.0
* add skip for check exist method 
* add handler for user methods
* fix user id replacing
## 2.4.0
* add access checkout by user id
## 2.3.0
* add support for tokens in get params
## 2.2.0
* add websocket proxy
## 2.1.0
* fix proxy path
* add skip authenticate
* add snapshot version
## 2.0.0
* add integration with isp-config-service 2.0
## 1.3.0
* add unload requests
## 1.2.0
* add snapshot account
## 1.1.0
* add token verification via JWT
* add accounting for applications
* add optional cache for application tokens
