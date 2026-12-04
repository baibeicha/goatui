# GoatUI

[English](README.md)

Фреймворк для создания терминальных пользовательских интерфейсов (TUI) на языке Go в архитектуре, вдохновлённой Elm.

[![Go Report Card](https://goreportcard.com/badge/github.com/baibeicha/goatui)](https://goreportcard.com/report/github.com/baibeicha/goatui)
[![Go Reference](https://pkg.go.dev/badge/github.com/baibeicha/goatui.svg)](https://pkg.go.dev/github.com/baibeicha/goatui)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

GoatUI написан на Go и использует только `golang.org/x/sys` в качестве прямой зависимости. Фреймворк реализует однонаправленный поток данных (TEA), двойную буферизацию с посимвольным сравнением (diff-рендеринг), 24-битный цвет TrueColor RGB, расчёт ширины многосимвольных графемных кластеров Unicode, физические пружинные и easing-анимации, графические протоколы терминала (Kitty, iTerm2, Sixel, Half-Block TrueColor, Braille), командную палитру Omnibar с нечётким поиском, встраиваемый виджет терминала на базе PTY, а также встроенные экраны файлового менеджера и HTTP-просмотрщика.

---

## Возможности

- **Архитектура TEA (`pkg/tea`)**:
  - Однонаправленная архитектура (`Init`, `Update`, `View`), вдохновлённая Elm и Bubbletea.
  - Потокобезопасное пакетирование команд (`tea.Batch`, `tea.Sequence`).
  - Отслеживание изменения размера терминала через сигналы ОС и опрос, а также ограничение частоты кадров (`WithFPS`).
  - `FocusManager` для управления перемещением фокуса клавиатуры между компонентами `Focusable`.
- **Двойная буферизация и графемные кластеры (`pkg/core`)**:
  - Сравнение переднего и заднего буферов ячеек с поддержкой синхронизированного вывода Mode 2026 для сокращения числа ANSI-последовательностей.
  - Поддержка 24-битного цвета TrueColor RGB, 256-цветной и 16-цветной палитр.
  - Расчёт ширины и отрисовка многосимвольных графемных кластеров Unicode (`StringWidth`, `RuneWidth`), включая ZWJ-последовательности, комбинируемые диакритические знаки, селекторы вариантов, модификаторы тона кожи и флаги региональных индикаторов, с прямоугольным отсечением области (`Buffer.SetClip`).
- **Компоновка и декларативный UI (`pkg/layout`, `pkg/ui`, `pkg/style`)**:
  - Решатель ограничений в стиле Flexbox (`Fixed`, `Percent`, `Flex`, `FlexMin`, `FlexBounded`, `Min`, `Max`, `Ratio`).
  - Декларативные примитивы `ui` (`VBox`, `HBox`, `Card`, `StatCard`, `Badge`, `KeyHints`, `FormField`, `ScrollView`, `ToastManager`).
  - Блочная модель с отступами, рамками и заголовками внутри рамок (`Style.Title(...)`).
- **Движок тем на YAML (`pkg/theme`)**:
  - Переключение тем во время выполнения и горячая перезагрузка при изменении файла (`pkg/theme/watcher.go`).
  - Встроенные пресеты: `GoatDark`, `SynodicDark`, `Dracula`, `CatppuccinMocha`, `Nord`, `Monokai`, `Cyberpunk`, `Matrix`, `Forest`.
- **Trie-маршрутизатор URL и оконный менеджер (`pkg/router`, `pkg/window`)**:
  - Навигация по стеку экранов с маршрутизацией URL (`goat://...`, `file://...`, `http://...`), параметрами пути и query-параметрами.
  - Модальные диалоговые окна (`AlertModal`, `ConfirmModal`, `InputModal`, `PasswordModal`).
  - Встроенная командная палитра **Omnibar** (`Ctrl+K`) с нечётким поиском, сортировкой по релевантности, подсветкой совпадений, историей команд и автодополнением по `Tab`.
- **Ролевое управление доступом (`pkg/security`)**:
  - Защитники маршрутов и middleware проверки ролей и разрешений (`RequireAuth`, `RequireRole`, `RequirePermission`).
  - Проверка прав доступа и видимости на уровне компонентов через `SecurityManager`.
- **Библиотека виджетов (`pkg/widgets`, `pkg/terminal`)**:
  - **VirtualTable и VirtualList**: Виртуализированная прокрутка для больших наборов данных, поддержка колеса мыши и динамический расчёт ширины колонок.
  - **TextInput и TextArea**: Однострочное поле ввода (маскирование пароля, сочетания клавиш readline, валидация через `pkg/validation`) и многострочный редактор `TextArea` (вертикальная/горизонтальная прокрутка, опциональная нумерация строк, режим только для чтения, поддержка мыши).
  - **TerminalWidget и VTerm**: Встраиваемый эмулятор терминала с декодированием ANSI/VT-последовательностей, 16/256/TrueColor SGR, альтернативным буфером экрана, историей прокрутки и кроссплатформенными PTY-сессиями (`StartShell` через ConPTY на Windows, PTY на Linux и каналы shell на BSD/macOS).
  - **DataGridWidget и MarkdownRenderer**: Табличная сетка с пагинацией, фильтрацией и экспортом в CSV, а также рендерер Markdown.
  - **Интерактивные элементы управления**: `Tabs`, `TreeView`, `Checkbox`/`CheckboxGroup`, `RadioButton`/`RadioGroup`, `Button`, `Select`, `Slider`, `Divider`, `Spinner`, `ColorPickerModal`, `Gauge`, `Sparkline`, `Histogram` и `BrailleCanvas`.
  - **ScrollView**: Контейнер с вертикальной прокруткой, отсечением по области просмотра и опциональной полосой прокрутки для любого `ui.View`.
- **Физика и анимации (`pkg/animation`)**:
  - Пружинная динамика с настраиваемой жёсткостью, затуханием и массой.
  - Кривые сглаживания (`Linear`, `EaseInQuad`..`EaseInOutBounce` и др.), `SequenceController`, `ParallelController` и `SmoothFloat`.
  - Двумерная система частиц `ParticleSystem` для эффектов конфетти и искр.
- **Терминальная графика и медиа (`pkg/media`)**:
  - Автоопределение возможностей терминала (`DetectProtocol`) в порядке приоритета: **Kitty Graphics** (`KittyEncoder`), **iTerm2 Inline Images** (`ITerm2Encoder`), **DEC Sixel** (`SixelEncoder`), **Half-Block TrueColor** (`HalfBlockRenderer` с билинейным/площадным ресемплингом и коррекцией соотношения сторон) и **Braille** (`BrailleRenderer`, матрица точек 2x4).
  - `ImageWidget` и `VideoPlayerWidget` с поддержкой анимированных GIF и режимов масштабирования (`ScaleFit`, `ScaleFill`, `ScaleStretch`).
- **Встроенные сервисы (`pkg/services`)**:
  - **Файловый менеджер** (`explorer.FileExplorerScreen`): Навигация по каталогам, адресная строка (breadcrumbs), множественный выбор файлов, вырезание/копирование/вставка, удаление, предпросмотр файлов и настраиваемые режимы иконок (`ASCII`, `Unicode`, `NerdFont`, `Emoji`).
  - **HTTP/HTTPS-просмотрщик** (`network.HTTPViewerScreen`): Асинхронный инспектор HTTP GET (`FetchURLCmd`), отображающий код статуса, задержку, переключаемые заголовки и форматированный JSON/прокручиваемое тело ответа.

---

## Быстрый старт

### Установка

```bash
go get github.com/baibeicha/goatui@v0.1.0-b.1
```

Или установка последней версии:

```bash
go get github.com/baibeicha/goatui@latest
```

### Минимальное TEA-приложение

```go
package main

import (
	"fmt"
	"os"

	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
)

type model struct {
	counter int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Key.HasCtrl() && msg.Key.Rune == 'c' {
			return m, tea.Quit
		}
		switch msg.Key.Type {
		case input.KeyEsc:
			return m, tea.Quit
		case input.KeyUp:
			m.counter++
		case input.KeyDown:
			m.counter--
		case input.KeyRune:
			switch msg.Key.Rune {
			case 'q', 'Q':
				return m, tea.Quit
			case '+', '=':
				m.counter++
			case '-':
				m.counter--
			}
		}
	}
	return m, nil
}

func (m model) View(frame *tea.Frame) {
	area := frame.Area()
	if area.IsEmpty() {
		return
	}

	box := style.NewStyle().
		Border(style.BorderRounded).
		BorderForeground(cell.ColorHex("#00D2FF")).
		Title(" GoatUI Counter ").
		AlignCenter().
		AlignMiddle()

	text := fmt.Sprintf("Counter: %d\n\n[Up/+] Increment  [Down/-] Decrement  [Q/Esc] Quit", m.counter)
	box.Draw(frame.Buffer, area, text)
}

func main() {
	if _, err := tea.NewProgram(model{}).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

---

## Запуск примеров

### 1. Многоэкранное приложение (`examples/desktop_app`)

Приложение с несколькими экранами, демонстрирующее `WindowManager`, `Router`, защитники маршрутов RBAC, `FileExplorerScreen`, `HTTPViewerScreen` (через `http://...` в Omnibar), `ImageWidget`, `VideoPlayerWidget` и `ParticleSystem`:

```bash
go run ./examples/desktop_app
```

Основные клавиши управления:
- `1` .. `6`: Переключение вкладок (`Dashboard`, `Processes`, `Admin`, `Settings`, `Files`, `Media`)
- `Ctrl+K`: Открыть палитру команд Omnibar и навигатор URL/файлов (`http://...`, `https://...`, `file://...`, `/files/...`, `/processes/...`)
- `Tab`: Автодополнение путей и команд в Omnibar
- `T`: Переключение роли Admin/Guest (демонстрация RBAC)
- `I` (во вкладках Settings / Explorer): Переключение режима иконок файлового менеджера (`ASCII` -> `Unicode` -> `NerdFont` -> `Emoji`)
- `C` (во вкладке Media): Запуск эффектов частиц (`M`: переключение Braille/Half-block, `P`: пауза/воспроизведение видео, `N`: следующий кадр, `F`: режим масштабирования, `B`: запуск пружинной анимации)
- `Esc`: Возврат на предыдущий экран или закрытие модального окна; `Q`: Выход

### 2. Быстрый дашборд (`examples/quick_dashboard`)

Дашборд на основе `goatui.NewApp` (`app.go`) с карточками `StatCard`, `Histogram`, `Spinner`, `CheckboxGroup`, `RadioGroup`, `Slider`, `Select`, `Button`, уведомлениями toast и модальными диалогами:

```bash
go run ./examples/quick_dashboard
```

### 3. Витрина виджетов (`examples/showcase`)

Демонстрация низкоуровневой компоновки, `BrailleCanvas`, `Sparkline`, `Gauge`, `VirtualTable` и областей с обработкой кликов мыши:

```bash
go run ./examples/showcase
```

---

## Тестирование

Запуск всех модульных и интеграционных тестов с детектором гонок:

```bash
go test -race -count=1 ./...
```

Безголовое (headless) тестирование интерфейса выполняется с помощью `testkit.MockDriver` и `testkit.ScreenHarness`:
- `testkit.NewMockDriver(width, height)` подаёт события клавиатуры, мыши и изменения размера без физического TTY.
- `testkit.NewScreenHarness(width, height)` декодирует ANSI-вывод из `MockDriver.OutBytes()` через `VTerm`, позволяя проверять содержимое экрана методами `Lines()`, `Line(y)`, `Contains(substr)`, `AssertContains(t, substr)` и `Cell(x, y)`.

---

## Структура репозитория

```text
goatui/
├── examples/
│   ├── desktop_app/     # Многоэкранное приложение с WindowManager, Router, RBAC и сервисами
│   ├── quick_dashboard/ # Дашборд и элементы управления на базе goatui.NewApp
│   └── showcase/        # Витрина виджетов и компоновки
├── pkg/
│   ├── animation/       # Пружины, кривые сглаживания, частицы и последовательности анимаций
│   ├── core/
│   │   ├── buffer/      # Буфер ячеек, отсечение, расчёт ширины рун и графем
│   │   ├── cell/        # 24-битные TrueColor-ячейки и атрибуты стиля текста
│   │   └── renderer/    # Двойная буферизация и diff-рендеринг терминала (Mode 2026)
│   ├── driver/          # Кроссплатформенный raw-драйвер терминала и парсер ввода Kitty/VT
│   ├── layout/          # Ограничения Flexbox и позиционирование блоков
│   ├── media/           # Графика Kitty, iTerm2, Sixel, Half-block и Braille
│   ├── router/          # Trie-маршрутизатор URL и контекст маршрута
│   ├── security/        # Ролевое управление доступом (RBAC) и разрешения
│   ├── services/
│   │   ├── explorer/    # Файловый менеджер с множественным выбором и наборами иконок
│   │   └── network/     # Асинхронный просмотрщик HTTP/HTTPS-ответов
│   ├── spatial/         # Прямоугольники, 2D-координаты и карта hit-test областей
│   ├── style/           # Стилизация, рамки и оформление блоков
│   ├── tea/             # Реактивный runtime в стиле Elm, Frame, FocusManager
│   ├── terminal/        # Эмулятор VTerm ANSI, PTYSession, TerminalWidget
│   ├── testkit/         # MockDriver и ScreenHarness для headless-тестирования
│   ├── theme/           # YAML-определения тем и отслеживание изменений файлов
│   ├── ui/              # Декларативные VBox/HBox, Cards, ScrollView, Toasts
│   ├── validation/      # Декларативные правила валидации полей и форм
│   ├── widgets/         # VirtualTable, TextInput, TextArea, DataGrid, Markdown и др.
│   └── window/          # WindowManager, жизненный цикл Screen, модальные окна, Omnibar
├── themes/              # Встроенные цветовые схемы YAML (cyberpunk.yaml, matrix.yaml)
├── app.go               # Высокоуровневая обёртка App
├── goatui.go            # Фасад фреймворка
├── README.md
└── README.ru.md
```

---

## Лицензия

Проект распространяется под лицензией MIT — подробности см. в файле [LICENSE](LICENSE).
