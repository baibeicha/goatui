# Package `explorer`

Import path: `github.com/baibeicha/goatui/pkg/services/explorer`

Package `explorer` provides an interactive dual-pane file explorer screen (`FileExplorerScreen`) with live media, text, and hex inspection, multi-selection, clipboard operations, and configurable icon modes.

## Variables

- `IconModeNames = [4]string{"ASCII", "Unicode", "NerdFont", "Emoji"}`: Maps `IconMode` to display name.

## Functions

- `FormatSize(bytes int64) string`: Returns human-readable formatted file size.
- `GetIcon(mode IconMode, isDir bool, ext string) string`: Returns the icon for a file entry based on `mode`.
- `IconWidth(mode IconMode) int`: Returns the display width of icons in `mode`.

## Types

### IconMode

`type IconMode int` — icon set for files and directories:
- `IconModeASCII IconMode = iota`
- `IconModeUnicode`
- `IconModeNerdFont`
- `IconModeEmoji`

Methods:
- `(m IconMode) NextMode() IconMode`
- `(m IconMode) String() string`

### PreviewType

`type PreviewType int` — inspector preview mode for a selected item:
- `PreviewNone PreviewType = iota`
- `PreviewDirectory`
- `PreviewImage`
- `PreviewVideo`
- `PreviewText`
- `PreviewHex`

### Entry

Represents a file or directory item with metadata.

Fields:
- `Name string`, `Path string`, `IsDir bool`, `Size int64`, `ModTime time.Time`, `Mode os.FileMode`, `Ext string`

Method:
- `(e Entry) Icon() string` (Deprecated: use `GetIcon` instead).

### FileExplorerScreen

Interactive dual-pane file explorer screen. Embeds `window.BaseScreen` and has unexported fields.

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
