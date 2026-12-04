# Пакет `window`

Путь импорта: `github.com/baibeicha/goatui/pkg/window`

Пакет `window` предоставляет стековую навигацию экранов (`WindowManager`, `Screen`, `BaseScreen`), модальные диалоги (`Modal`, `InputModal`, `AlertModal`, `ConfirmModal`), интерактивную палитру команд (`Omnibar`) и экран отказа в доступе (`AccessDeniedScreen`).

## Функции

- `CloseModal() tea.Msg`: Возвращает `CloseModalMsg` для закрытия активного модального окна.
- `Navigate(url string) tea.Cmd`: Возвращает `tea.Cmd` для перехода по маршруту `url`.
- `NavigateReplace(url string) tea.Cmd`: Возвращает `tea.Cmd` для замены текущего верхнего экрана маршрутом `url`.
- `Pop() tea.Msg`: Возвращает `PopMsg` для возврата к предыдущему экрану.
- `ShowModal(m Modal) tea.Cmd`: Возвращает `tea.Cmd` для отображения модального окна `m`.
- `ToggleOmnibar() tea.Msg`: Возвращает `ToggleOmnibarMsg` для открытия или закрытия Omnibar.
- `ToggleRole() tea.Msg`: Возвращает `ToggleRoleMsg` для переключения роли пользователя.

## Типы

### Screen

`type Screen interface` — определяет контракт и жизненный цикл полноэкранной сцены или страницы.

Методы:
- `Init() tea.Cmd`
- `Update(msg tea.Msg) (Screen, tea.Cmd)`
- `View(f *tea.Frame)`
- `OnMount(ctx *router.RouteContext)`
- `OnPause()`
- `OnResume()`
- `OnDestroy()`

### Destroyer

`type Destroyer interface` — опциональный интерфейс для очистки ресурсов экрана:
- `OnDestroy()`

### BaseScreen

`type BaseScreen struct{}` — предоставляет пустые реализации по умолчанию для всех методов жизненного цикла `Screen` (`Init`, `OnMount`, `OnPause`, `OnResume`, `OnDestroy`, `Update`, `View`).

### Сообщения

- `CloseModalMsg struct{}`: Запрашивает закрытие активного модального окна.
- `NavigateMsg struct { URL string }`: Запрашивает переход по URL-маршруту.
- `NavigateReplaceMsg struct { URL string }`: Запрашивает замену текущего верхнего экрана новым URL-маршрутом.
- `PopMsg struct{}`: Запрашивает снятие текущего верхнего экрана со стека навигации.
- `ShowModalMsg struct { Modal Modal }`: Запрашивает открытие модального окна.
- `ToggleOmnibarMsg struct{}`: Переключает оверлей палитры команд Omnibar.
- `ToggleRoleMsg struct{}`: Запрашивает глобальное переключение между ролями Admin и Guest.

### Modal

`type Modal interface` — расширяет `Screen` границами геометрии и управлением затемнением фона:
- `Screen`
- `Bounds(area buffer.Rect) buffer.Rect`
- `BackdropDim() bool`

Конструкторы:
- `AlertModal(title, message string, onDismiss func() tea.Cmd) Modal`: Создаёт диалог предупреждения с кнопкой OK.
- `ConfirmModal(title, message string, onConfirm, onCancel func() tea.Cmd) Modal`: Создаёт диалог с кнопками Confirm и Cancel.

### InputModal

Предоставляет диалог с полем ввода текста. Встраивает `BaseScreen` и содержит неэкспортируемые поля.

Конструкторы:
- `NewInputModal(title, prompt, defaultValue string, onConfirm func(string) tea.Cmd, onCancel func() tea.Cmd) *InputModal`
- `NewPasswordModal(title, prompt string, onConfirm func(string) tea.Cmd, onCancel func() tea.Cmd) *InputModal`

Методы:
- `(i *InputModal) BackdropDim() bool`
- `(i *InputModal) Bounds(area buffer.Rect) buffer.Rect`
- `(i *InputModal) SetPasswordMode(enable bool) *InputModal`
- `(i *InputModal) Update(msg tea.Msg) (Screen, tea.Cmd)`
- `(i *InputModal) View(f *tea.Frame)`

### AccessDeniedScreen

Отображается, когда guard-проверки маршрута отклоняют навигацию. Встраивает `BaseScreen` и содержит неэкспортируемые поля.

Поля:
- `Reason string`
- `Path string`

Конструктор и методы:
- `NewAccessDeniedScreen(reason, path string) *AccessDeniedScreen`
- `(s *AccessDeniedScreen) OnMount(ctx *router.RouteContext)`
- `(s *AccessDeniedScreen) SetSuggestedRoutes(routes ...string) *AccessDeniedScreen`: Настраивает опциональные резервные маршруты, доступные по цифровым клавишам `'1'..'9'`.
- `(s *AccessDeniedScreen) Update(msg tea.Msg) (Screen, tea.Cmd)`
- `(s *AccessDeniedScreen) View(f *tea.Frame)`

### OmniItem

Представляет элемент действия в результатах поиска Omnibar.

Поля:
- `Title string`
- `Description string`
- `Route string`
- `Action func() tea.Cmd`

### Omnibar

Предоставляет интерактивную палитру команд и панель URL-навигации. Содержит неэкспортируемые поля.

Конструктор:
- `NewOmnibar() *Omnibar`

Методы:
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

Координирует стек навигации экранов, модальные оверлеи, URL-маршрутизатор и Omnibar. Реализует `tea.Model`. Содержит неэкспортируемые поля.

Конструктор:
- `NewWindowManager(r *router.Router) *WindowManager`

Методы:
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
