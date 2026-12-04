# Package `security`

Import path: `github.com/baibeicha/goatui/pkg/security`

Package `security` provides authentication state management (`SecurityManager`, `User`) and route authorization middlewares (`RequireAuth`, `RequireRole`, `RequirePermission`, `Require`).

## Functions

Route guard middlewares (if unauthorized, they redirect to `fallbackURL` if non-empty, or render an `AccessDeniedScreen`):
- `RequireAuth(fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Enforces that a user is logged in.
- `RequireRole(role string, fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Enforces that the active user possesses `role`.
- `RequirePermission(perm string, fallbackURL string, smOpt ...*SecurityManager) router.Middleware`: Enforces that the active user possesses `perm`.
- `Require(predicate func(user *User, ctx *router.RouteContext) bool, fallbackURL, reason string, smOpt ...*SecurityManager) router.Middleware`: Enforces a custom authorization predicate.

## Types

### User

Represents an authenticated identity with assigned roles and permissions.

Fields:
- `ID string`
- `Username string`
- `Roles []string`
- `Permissions []string`
- `Metadata map[string]any`

Methods:
- `(u *User) HasPermission(perm string) bool`: Checks if the user possesses `perm`.
- `(u *User) HasRole(role string) bool`: Checks if the user possesses `role` (case-insensitive).

### SecurityManager

Coordinates authentication state, sessions, and active credentials. Has unexported fields.

Constructors:
- `Default() *SecurityManager`: Returns the global `SecurityManager` instance.
- `NewSecurityManager() *SecurityManager`: Creates an unauthenticated security manager.

Methods:
- `(sm *SecurityManager) CurrentUser() *User`: Returns the active user, or `nil` if unauthenticated.
- `(sm *SecurityManager) IsAuthenticated() bool`: Returns `true` if a user is logged in.
- `(sm *SecurityManager) Login(user *User, token string)`: Authenticates a user and optionally sets a security token.
- `(sm *SecurityManager) Logout()`: Clears the current authentication state.
- `(sm *SecurityManager) Token() string`: Returns the active session/bearer token.
