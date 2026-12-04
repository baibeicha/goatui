# Документация GoatUI

[English version](README.md)

Модуль: `github.com/baibeicha/goatui` (Go 1.26.0)

GoatUI — это фреймворк для создания терминальных пользовательских интерфейсов (TUI) на Go, построенный вокруг архитектуры The Elm Architecture (`tea`), 16-байтовой сетки ячеек (`core/cell`, `core/buffer`), рендеринга с двойной буферизацией (`core/renderer`), системы макетов на ограничениях (`layout`) и набора интерактивных виджетов и сервисов.

## Пакеты

### Ядро и рендеринг
- [`core/cell`](ru/packages/core-cell.md) — 16-байтовая ячейка терминала, модели цвета (ANSI16, ANSI256, RGB) и битовые флаги стилей.
- [`core/buffer`](ru/packages/core-buffer.md) — 2D-сетка ячеек, геометрия `Rect`, ширина символов Unicode, выравнивание текста, отсечение, оверлеи и графемные кластеры.
- [`core/renderer`](ru/packages/core-renderer.md) — рендерер с двойной буферизацией и посимвольным сравнением, минимизация SGR, управление курсором и синхронизированный вывод Mode 2026.

### Драйвер терминала и ввод
- [`driver`](ru/packages/driver.md) — интерфейс драйвера терминала ОС, параметры конфигурации и хуки аварийного восстановления.
- [`driver/input`](ru/packages/driver-input.md) — унифицированные события клавиатуры, мыши, изменения размера, вставки, фокуса, протокола Kitty и парсер ввода.

### Среда выполнения, макет и стилизация
- [`tea`](ru/packages/tea.md) — среда выполнения The Elm Architecture (`Model`, `Msg`, `Cmd`, `Program`, `Frame`, `FrameArena`, `FocusManager`).
- [`layout`](ru/packages/layout.md) — решатель горизонтального и вертикального разбиения областей на основе ограничений.
- [`style`](ru/packages/style.md) — иммутабельный fluent-конструктор `Style`, пресеты рамок и слияние символов псевдографики.
- [`theme`](ru/packages/theme.md) — семантические палитры, встроенные темы, разбор YAML и отслеживание изменений в каталоге.
- [`spatial`](ru/packages/spatial.md) — пространственная карта с учётом Z-индекса для hit-тестирования мыши.

### UI, виджеты и навигация
- [`ui`](ru/packages/ui.md) — декларативные контейнеры (`HBox`, `VBox`), форматированный текст (`Span`, `Line`), `Card`, `FormField`, `ScrollView`, `ToastManager` и `RenderStream`.
- [`widgets`](ru/packages/widgets.md) — интерактивные виджеты и визуализация данных (кнопки, поля ввода, таблицы, графики, Markdown, палитра цвета).
- [`window`](ru/packages/window.md) — стековая навигация экранов (`WindowManager`, `Screen`), модальные окна, `Omnibar` и `AccessDeniedScreen`.
- [`router`](ru/packages/router.md) — URL-маршрутизатор на базе Trie с параметрами пути, query-строками, middleware и `SessionStore`.
- [`security`](ru/packages/security.md) — управление аутентификацией (`SecurityManager`, `User`) и middleware-ограничители маршрутов.
- [`validation`](ru/packages/validation.md) — компонуемые правила валидации строк, валидатор поля `Validator` и формы `Form`.

### Анимации, медиа и встроенный терминал
- [`animation`](ru/packages/animation.md) — кривые сглаживания, интерполяция, `AnimationController`, последовательности, пружинная физика и системы частиц.
- [`media`](ru/packages/media.md) — отображение изображений и анимированных GIF в терминале (Kitty, iTerm2, Sixel, Half-Block, Braille).
- [`terminal`](ru/packages/terminal.md) — эмулятор виртуального терминала (`VTerm`), кроссплатформенные PTY-сессии и `TerminalWidget`.

### Сервисы и тестирование
- [`services/explorer`](ru/packages/services-explorer.md) — двухпанельный интерактивный файловый менеджер с предпросмотром.
- [`services/network`](ru/packages/services-network.md) — интерактивный экран HTTP/HTTPS-инспектора.
- [`testkit`](ru/packages/testkit.md) — headless-драйвер `MockDriver` и `ScreenHarness` для автоматического тестирования.
