# Пакет `theme`

Путь импорта: `github.com/baibeicha/goatui/pkg/theme`

Пакет `theme` предоставляет семантические цветовые палитры, пресеты рамок, встроенные темы, разбор тем из YAML, потокобезопасное переключение тем и отслеживание изменений в каталоге (hot-reload).

## Переменные

Встроенные пресеты `Theme`:
- `Dracula`
- `CatppuccinMocha`
- `Nord`
- `Monokai`
- `SynodicDark`
- `GoatDark`
- `Cyberpunk`
- `Matrix`
- `Forest`

## Функции

- `SwitchTheme(name string) tea.Cmd`: Возвращает `tea.Cmd`, отправляющую `ThemeChangedMsg` в цикл событий.

## Типы

### BorderConfig

Содержит разрешённые стили рамок для окон и таблиц.

Поля:
- `Name string`
- `Border style.Border`
- `TableBorder widgets.TableBorder`

### ColorPalette

Определяет основные семантические цвета темы.

Поля:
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

Инкапсулирует семантические цвета и рамки.

Поля:
- `Name string`
- `Colors ColorPalette`
- `Borders BorderConfig`

Функции:
- `Current() Theme`: Возвращает активную глобальную тему.
- `ParseThemeYAML(content string) (Theme, error)`: Разбирает YAML / key-value конфигурацию темы в структуру `Theme`.

### ThemeChangedMsg

Отправляется при изменении или переключении темы.

Поля:
- `Theme Theme`

### ThemeManager

Управляет зарегистрированными темами, выбором активной темы и горячей перезагрузкой. Содержит неэкспортируемые поля.

Конструкторы:
- `Default() *ThemeManager`: Возвращает глобальный синглтон `ThemeManager`.
- `NewThemeManager() *ThemeManager`: Создаёт новый менеджер тем с зарегистрированными пресетами по умолчанию.

Методы:
- `(tm *ThemeManager) AvailableThemes() []string`: Возвращает срез всех уникальных имён зарегистрированных тем.
- `(tm *ThemeManager) Current() Theme`: Возвращает активную тему потокобезопасным способом.
- `(tm *ThemeManager) Register(t Theme)`: Добавляет тему в библиотеку менеджера.
- `(tm *ThemeManager) SetTheme(name string) (Theme, bool)`: Переключает активную тему по имени.
- `(tm *ThemeManager) LoadFile(filePath string) (Theme, error)`: Читает и разбирает YAML-файл темы с диска и регистрирует её.
- `(tm *ThemeManager) LoadDirectory(dir string) ([]Theme, error)`: Сканирует каталог на наличие файлов `.yaml`/`.yml` и регистрирует найденные темы.
- `(tm *ThemeManager) WatchDirectory(dir string, interval time.Duration, onChange func(Theme)) func()`: Опрашивает каталог тем в фоне и перезагружает темы при изменениях; возвращает функцию отмены.
