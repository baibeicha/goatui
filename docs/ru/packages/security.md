# Пакет `security`

Путь импорта: `github.com/baibeicha/goatui/pkg/security`

Пакет `security` предоставляет управление состоянием аутентификации (`SecurityManager`, `User`) и middleware-проверки доступа для маршрутов (`RequireAuth`, `RequireRole`, `RequirePermission`, `Require`).

## Функции

Middleware-ограничители маршрутов (при отказе в доступе перенаправляют на `fallbackURL`, если он не пуст, либо отображают `AccessDeniedScreen`):
- `RequireAuth(fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Требует, чтобы пользователь был аутентифицирован.
- `RequireRole(role string, fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Требует наличия роли `role` у активного пользователя.
- `RequirePermission(perm string, fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Требует наличия разрешения `perm` у активного пользователя.
- `Require(predicate func(user *User, ctx *router.RouteContext) bool, fallbackURL, reason string, smOpt ...*SecurityManager) router.Middleware`: Проверяет пользовательский предикат авторизации.

## Типы

### User

Представляет аутентифицированного пользователя с назначенными ролями и разрешениями.

Поля:
- `ID string`
- `Username string`
- `Roles []string`
- `Permissions []string`
- `Metadata map[string]any`

Методы:
- `(u *User) HasPermission(perm string) bool`: Проверяет наличие разрешения `perm`.
- `(u *User) HasRole(role string) bool`: Проверяет наличие роли `role` (без учёта регистра).

### SecurityManager

Управляет состоянием аутентификации, сессиями и активными учётными данными. Содержит неэкспортируемые поля.

Конструкторы:
- `Default() *SecurityManager`: Возвращает глобальный экземпляр `SecurityManager`.
- `NewSecurityManager() *SecurityManager`: Создаёт неаутентифицированный менеджер безопасности.

Методы:
- `(sm *SecurityManager) CurrentUser() *User`: Возвращает активного пользователя или `nil`.
- `(sm *SecurityManager) IsAuthenticated() bool`: Возвращает `true`, если пользователь вошёл в систему.
- `(sm *SecurityManager) Login(user *User, token string)`: Аутентифицирует пользователя и опционально сохраняет токен.
- `(sm *SecurityManager) Logout()`: Очищает текущее состояние аутентификации.
- `(sm *SecurityManager) Token() string`: Возвращает активный токен сессии.
