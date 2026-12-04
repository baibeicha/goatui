# Пакет `explorer`

Путь импорта: `github.com/baibeicha/goatui/pkg/services/explorer`

Пакет `explorer` предоставляет интерактивный двухпанельный файловый менеджер (`FileExplorerScreen`) с предпросмотром медиа, текста и hex, множественным выбором, буфером обмена и настраиваемыми режимами иконок.

## Переменные

- `IconModeNames = [4]string{"ASCII", "Unicode", "NerdFont", "Emoji"}`: Сопоставляет `IconMode` с отображаемым именем.

## Функции

- `FormatSize(bytes int64) string`: Возвращает человекочитаемый размер файла.
- `GetIcon(mode IconMode, isDir bool, ext string) string`: Возвращает иконку для файла или каталога в соответствии с `mode`.
- `IconWidth(mode IconMode) int`: Возвращает визуальную ширину иконок в `mode`.

## Типы

### IconMode

`type IconMode int` — набор иконок для файлов и каталогов:
- `IconModeASCII IconMode = iota`
- `IconModeUnicode`
- `IconModeNerdFont`
- `IconModeEmoji`

Методы:
- `(m IconMode) NextMode() IconMode`
- `(m IconMode) String() string`

### PreviewType

`type PreviewType int` — режим предпросмотра выбранного элемента:
- `PreviewNone PreviewType = iota`
- `PreviewDirectory`
- `PreviewImage`
- `PreviewVideo`
- `PreviewText`
- `PreviewHex`

### Entry

Представляет файл или каталог с метаданными.

Поля:
- `Name string`, `Path string`, `IsDir bool`, `Size int64`, `ModTime time.Time`, `Mode os.FileMode`, `Ext string`

Метод:
- `(e Entry) Icon() string` (Устарело: используйте `GetIcon`).

### FileExplorerScreen

Интерактивный двухпанельный файловый менеджер. Встраивает `window.BaseScreen` и содержит неэкспортируемые поля.

- `NewFileExplorerScreen(initialDir string) *FileExplorerScreen`
- `(s *FileExplorerScreen) OnMount(ctx *router.RouteContext)`
- `(s *FileExplorerScreen) Update(msg tea.Msg) (window.Screen, tea.Cmd)`
- `(s *FileExplorerScreen) View(f *tea.Frame)`
- `(s *FileExplorerScreen) DrawInArea(f *tea.Frame, area buffer.Rect)`
- `(s *FileExplorerScreen) CurrentDir() string`
- `(s *FileExplorerScreen) SelectedFiles() []string`
- `(s *FileExplorerScreen) ClearSelection()`
- `(s *FileExplorerScreen) CopySelection()`
- `(s *FileExplorerScreen) CutSelection()`
- `(s *FileExplorerScreen) PasteClipboard()`
- `(s *FileExplorerScreen) DeleteSelection()`
- `(s *FileExplorerScreen) CreateNewFolder(name string)`
- `(s *FileExplorerScreen) IconMode() IconMode`
- `(s *FileExplorerScreen) SetIconMode(mode IconMode)`
- `(s *FileExplorerScreen) IsEditingPath() bool`
- `(s *FileExplorerScreen) IsFiltering() bool`
- `(s *FileExplorerScreen) ConsumesKey(k input.Key) bool`
