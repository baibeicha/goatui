# Package `window`

Import path: `github.com/baibeicha/goatui/pkg/window`

Package `window` provides screen stack navigation (`WindowManager`, `Screen`, `BaseScreen`), modal dialogs (`Modal`, `InputModal`, `AlertModal`, `ConfirmModal`), an interactive command palette (`Omnibar`), and access-denied handling (`AccessDeniedScreen`).

## Functions

- `CloseModal() tea.Msg`: Returns a `CloseModalMsg` to dismiss the active modal.
- `Navigate(url string) tea.Cmd`: Returns a `tea.Cmd` to navigate to `url`.
- `NavigateReplace(url string) tea.Cmd`: Returns a `tea.Cmd` to replace the current top screen with `url`.
- `Pop() tea.Msg`: Returns a `PopMsg` to go back to the previous screen.
- `ShowModal(m Modal) tea.Cmd`: Returns a `tea.Cmd` to display `m`.
- `ToggleOmnibar() tea.Msg`: Returns a `ToggleOmnibarMsg` to open or close the Omnibar.
- `ToggleRole() tea.Msg`: Returns a `ToggleRoleMsg` to toggle user role.

## Types

### Screen

`type Screen interface` — defines the contract and lifecycle for a fullscreen scene or page.

Methods:
- `Init() tea.Cmd`
- `Update(msg tea.Msg) (Screen, tea.Cmd)`
- `View(f *tea.Frame)`
- `OnMount(ctx *router.RouteContext)`
- `OnPause()`
- `OnResume()`
- `OnDestroy()`

### Destroyer

`type Destroyer interface` — optional interface for screens to clean up resources:
- `OnDestroy()`

### BaseScreen

`type BaseScreen struct{}` — provides default no-op implementations for all `Screen` lifecycle methods (`Init`, `OnMount`, `OnPause`, `OnResume`, `OnDestroy`, `Update`, `View`).

### Messages

- `CloseModalMsg struct{}`: Requests closing the active modal.
- `NavigateMsg struct { URL string }`: Requests navigation to a URL route.
- `NavigateReplaceMsg struct { URL string }`: Requests replacing the current top screen with a new URL route.
- `PopMsg struct{}`: Requests popping the current top screen from the navigation stack.
- `ShowModalMsg struct { Modal Modal }`: Requests opening a modal.
- `ToggleOmnibarMsg struct{}`: Toggles the Omnibar command palette overlay.
- `ToggleRoleMsg struct{}`: Requests toggling between Admin and Guest role globally.

### Modal

`type Modal interface` — extends `Screen` with geometry bounds and backdrop dimming control:
- `Screen`
- `Bounds(area buffer.Rect) buffer.Rect`
- `BackdropDim() bool`

Constructors:
- `AlertModal(title, message string, onDismiss func() tea.Cmd) Modal`: Creates an alert dialog with an OK button.
- `ConfirmModal(title, message string, onConfirm, onCancel func() tea.Cmd) Modal`: Creates a dialog with Confirm and Cancel buttons.

### InputModal

Provides a dialog with a text input field. Embeds `BaseScreen` and has unexported fields.

Constructors:
- `NewInputModal(title, prompt, defaultValue string, onConfirm func(string) tea.Cmd, onCancel func() tea.Cmd) *InputModal`
- `NewPasswordModal(title, prompt string, onConfirm func(string) tea.Cmd, onCancel func() tea.Cmd) *InputModal`

Methods:
- `(i *InputModal) BackdropDim() bool`
- `(i *InputModal) Bounds(area buffer.Rect) buffer.Rect`
- `(i *InputModal) SetPasswordMode(enable bool) *InputModal`
- `(i *InputModal) Update(msg tea.Msg) (Screen, tea.Cmd)`
- `(i *InputModal) View(f *tea.Frame)`

### AccessDeniedScreen

Displayed when route guards reject navigation. Embeds `BaseScreen` and has unexported fields.

Fields:
- `Reason string`
- `Path string`

Constructor & methods:
- `NewAccessDeniedScreen(reason, path string) *AccessDeniedScreen`
- `(s *AccessDeniedScreen) OnMount(ctx *router.RouteContext)`
- `(s *AccessDeniedScreen) SetSuggestedRoutes(routes ...string) *AccessDeniedScreen`: Configures optional fallback routes accessible via number keys `'1'..'9'`.
- `(s *AccessDeniedScreen) Update(msg tea.Msg) (Screen, tea.Cmd)`
- `(s *AccessDeniedScreen) View(f *tea.Frame)`

### OmniItem

Represents an actionable entry in the Omnibar search results.

Fields:
- `Title string`
- `Description string`
- `Route string`
- `Action func() tea.Cmd`

### Omnibar

Provides an interactive command palette and URL navigation bar. Has unexported fields.

Constructor:
- `NewOmnibar() *Omnibar`

Methods:
- `(o *Omnibar) AddItem(item OmniItem)`
- `(o *Omnibar) AddRoute(route string, description string)`
- `(o *Omnibar) Bounds(area buffer.Rect) buffer.Rect`
- `(o *Omnibar) Close()`
- `(o *Omnibar) CurrentAddress() string`
- `(o *Omnibar) HandleMouse(msg tea.MouseMsg, area buffer.Rect) (bool, tea.Cmd)`
- `(o *Omnibar) IsVisible() bool`
- `(o *Omnibar) Items() []OmniItem`
- `(o *Omnibar) Open()`
- `(o *Omnibar) SetCurrentAddress(addr string)`
- `(o *Omnibar) SetItems(items []OmniItem)`
- `(o *Omnibar) Toggle()`
- `(o *Omnibar) Update(msg tea.Msg) (bool, tea.Cmd)`
- `(o *Omnibar) View(f *tea.Frame)`

### WindowManager

Coordinates the screen navigation stack, modal overlays, URL router, and Omnibar. Implements `tea.Model`. Has unexported fields.

Constructor:
- `NewWindowManager(r *router.Router) *WindowManager`

Methods:
- `(wm *WindowManager) ActiveScreen() Screen`
- `(wm *WindowManager) CloseModal()`
- `(wm *WindowManager) Init() tea.Cmd`
- `(wm *WindowManager) Omnibar() *Omnibar`
- `(wm *WindowManager) Pop() tea.Cmd`
- `(wm *WindowManager) Push(screen Screen, ctx *router.RouteContext) tea.Cmd`
- `(wm *WindowManager) Router() *router.Router`
- `(wm *WindowManager) SetNotFoundScreen(s Screen) *WindowManager`
- `(wm *WindowManager) ShowModal(m Modal) tea.Cmd`
- `(wm *WindowManager) Update(msg tea.Msg) (tea.Model, tea.Cmd)`
- `(wm *WindowManager) View(f *tea.Frame)`
