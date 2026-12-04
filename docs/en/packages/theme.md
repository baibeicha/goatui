# Package `theme`

Import path: `github.com/baibeicha/goatui/pkg/theme`

Package `theme` provides semantic color palettes, border presets, built-in themes, YAML theme parsing, thread-safe theme switching, and directory hot-reload watching.

## Variables

Built-in `Theme` presets:
- `Dracula`
- `CatppuccinMocha`
- `Nord`
- `Monokai`
- `SynodicDark`
- `GoatDark`
- `Cyberpunk`
- `Matrix`
- `Forest`

## Functions

- `SwitchTheme(name string) tea.Cmd`: Returns a `tea.Cmd` that dispatches `ThemeChangedMsg` into the event loop.

## Types

### BorderConfig

Contains resolved border styles for windows and tables.

Fields:
- `Name string`
- `Border style.Border`
- `TableBorder widgets.TableBorder`

### ColorPalette

Defines the core semantic colors for a theme.

Fields:
- `Primary cell.Color`
- `Secondary cell.Color`
- `Background cell.Color`
- `Foreground cell.Color`
- `Success cell.Color`
- `Warning cell.Color`
- `Danger cell.Color`
- `Info cell.Color`
- `Muted cell.Color`
- `Accent cell.Color`

### Theme

Encapsulates semantic colors and borders.

Fields:
- `Name string`
- `Colors ColorPalette`
- `Borders BorderConfig`

Functions:
- `Current() Theme`: Returns the active global theme.
- `ParseThemeYAML(content string) (Theme, error)`: Parses a YAML / key-value theme configuration into a `Theme`.

### ThemeChangedMsg

Emitted when a theme is modified or switched.

Fields:
- `Theme Theme`

### ThemeManager

Coordinates registered themes, active theme selection, and hot-reload. Has unexported fields.

Constructors:
- `Default() *ThemeManager`: Returns the global singleton `ThemeManager`.
- `NewThemeManager() *ThemeManager`: Creates a new theme manager with default presets registered.

Methods:
- `(tm *ThemeManager) AvailableThemes() []string`: Returns a slice of all registered unique theme names.
- `(tm *ThemeManager) Current() Theme`: Returns the active theme in a thread-safe manner.
- `(tm *ThemeManager) Register(t Theme)`: Adds a theme to the manager's library.
- `(tm *ThemeManager) SetTheme(name string) (Theme, bool)`: Switches the active theme by name.
- `(tm *ThemeManager) LoadFile(filePath string) (Theme, error)`: Parses a YAML theme file from disk and registers it.
- `(tm *ThemeManager) LoadDirectory(dir string) ([]Theme, error)`: Scans a folder for `.yaml`/`.yml` files and registers all found themes.
- `(tm *ThemeManager) WatchDirectory(dir string, interval time.Duration, onChange func(Theme)) func()`: Polls a themes directory in the background and hot-reloads themes on changes; returns a cancel function.
