# Пакет `router`

Путь импорта: `github.com/baibeicha/goatui/pkg/router`

Пакет `router` предоставляет маршрутизацию URL на основе префиксного дерева (Trie) с параметрами пути, разбором query-строки, middleware и потокобезопасным хранилищем сессии.

## Функции

- `ParseURL(rawURL string) (string, map[string]string)`: Разбирает URL на путь и карту параметров запроса (query).

## Типы

### HandlerFunc

`type HandlerFunc func(ctx *RouteContext) any` — обрабатывает совпавший маршрут и обычно создаёт экземпляр `Screen`.

### Middleware

`type Middleware func(next HandlerFunc) HandlerFunc` — оборачивает `HandlerFunc` для предварительной или последующей обработки (например, аутентификация, логирование).

### RedirectMsg

Запрашивает переход на другой URL из обработчика или middleware.

Поля:
- `URL string`

Конструктор:
- `Redirect(url string) RedirectMsg`: Возвращает `RedirectMsg` для перенаправления.

### RouteContext

Инкапсулирует путь URL, извлечённые параметры пути, значения query-строки и данные сессии.

Поля:
- `Path string`
- `Pattern string`
- `Params map[string]string`
- `Query map[string]string`
- `Session *SessionStore`
- `UserData map[string]any`

Конструктор и методы:
- `NewRouteContext(path string, session *SessionStore) *RouteContext`
- `(c *RouteContext) HasParam(key string) bool`
- `(c *RouteContext) Param(key string) string`
- `(c *RouteContext) HasQuery(key string) bool`
- `(c *RouteContext) QueryParam(key string) string`

### Router

URL-маршрутизатор на базе Trie с параметрами пути, query-строками и middleware. Содержит неэкспортируемые поля.

Конструктор:
- `NewRouter() *Router`

Методы:
- `(r *Router) Handle(pattern string, handler HandlerFunc, middlewares ...Middleware) *Router`: Регистрирует обработчик для `pattern` с опциональными middleware маршрута.
- `(r *Router) Use(middlewares ...Middleware) *Router`: Регистрирует глобальные middleware маршрутизатора.
- `(r *Router) Match(rawURL string) (HandlerFunc, *RouteContext, bool)`: Разрешает путь URL и query-строку в зарегистрированный обработчик и контекст.
- `(r *Router) Routes() []string`: Возвращает все зарегистрированные шаблоны маршрутов в порядке определения.
- `(r *Router) Session() *SessionStore`: Возвращает хранилище сессии маршрутизатора.

### SessionStore

Потокобезопасное хранилище ключ-значение в памяти между переходами экранов. Содержит неэкспортируемые поля.

Конструктор:
- `NewSessionStore() *SessionStore`

Методы:
- `(s *SessionStore) Set(key string, val any)`
- `(s *SessionStore) Get(key string) (any, bool)`
- `(s *SessionStore) GetString(key string, fallback string) string`
- `(s *SessionStore) GetInt(key string, fallback int) int`
- `(s *SessionStore) GetBool(key string, fallback bool) bool`
- `(s *SessionStore) Delete(key string)`
- `(s *SessionStore) Clear()`
