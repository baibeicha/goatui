# Package `router`

Import path: `github.com/baibeicha/goatui/pkg/router`

Package `router` provides Trie-based URL route matching with path parameters, query string parsing, middlewares, and thread-safe session storage.

## Functions

- `ParseURL(rawURL string) (string, map[string]string)`: Decomposes a URL into path and query parameter map.

## Types

### HandlerFunc

`type HandlerFunc func(ctx *RouteContext) any` — handles a matched route and typically instantiates a `Screen`.

### Middleware

`type Middleware func(next HandlerFunc) HandlerFunc` — wraps a `HandlerFunc` to perform pre/post-processing (e.g., auth, logging).

### RedirectMsg

Requests navigation to another URL from within a handler or middleware.

Fields:
- `URL string`

Constructor:
- `Redirect(url string) RedirectMsg`: Returns a `RedirectMsg` for URL redirection.

### RouteContext

Encapsulates the URL path, extracted parameters, query string values, and session data.

Fields:
- `Path string`
- `Pattern string`
- `Params map[string]string`
- `Query map[string]string`
- `Session *SessionStore`
- `UserData map[string]any`

Constructor & methods:
- `NewRouteContext(path string, session *SessionStore) *RouteContext`
- `(c *RouteContext) HasParam(key string) bool`
- `(c *RouteContext) Param(key string) string`
- `(c *RouteContext) HasQuery(key string) bool`
- `(c *RouteContext) QueryParam(key string) string`

### Router

Trie-based URL router with path parameters, query strings, and middlewares. Has unexported fields.

Constructor:
- `NewRouter() *Router`

Methods:
- `(r *Router) Handle(pattern string, handler HandlerFunc, middlewares ...Middleware) *Router`: Registers a handler for `pattern` with optional route-specific middlewares.
- `(r *Router) Use(middlewares ...Middleware) *Router`: Registers global router middlewares.
- `(r *Router) Match(rawURL string) (HandlerFunc, *RouteContext, bool)`: Resolves a URL path and query string to its registered handler and extracted context.
- `(r *Router) Routes() []string`: Returns all registered route patterns in definition order.
- `(r *Router) Session() *SessionStore`: Returns the router's session storage.

### SessionStore

Thread-safe in-memory key-value storage across screen navigations. Has unexported fields.

Constructor:
- `NewSessionStore() *SessionStore`

Methods:
- `(s *SessionStore) Set(key string, val any)`
- `(s *SessionStore) Get(key string) (any, bool)`
- `(s *SessionStore) GetString(key string, fallback string) string`
- `(s *SessionStore) GetInt(key string, fallback int) int`
- `(s *SessionStore) GetBool(key string, fallback bool) bool`
- `(s *SessionStore) Delete(key string)`
- `(s *SessionStore) Clear()`
