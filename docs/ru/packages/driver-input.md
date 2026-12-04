# Пакет `input`

Путь импорта: `github.com/baibeicha/goatui/pkg/driver/input`

Пакет `input` предоставляет унифицированные типы событий ввода терминала (клавиатура, мышь, изменение размера, вставка, фокус, протокол клавиатуры Kitty) и парсер ANSI/VT-последовательностей.

## Константы

### Флаги модификаторов

Отображаются на биты `cell.Modifier`:
- `ModCtrl cell.Modifier = cell.AttrBold` (`1 << 0`)
- `ModAlt cell.Modifier = cell.AttrDim` (`1 << 1`)
- `ModSuper cell.Modifier = cell.AttrItalic` (`1 << 2`)
- `ModShift cell.Modifier = cell.AttrUnderline` (`1 << 3`)
- `ModMeta cell.Modifier = cell.AttrBlink` (`1 << 4`)
- `ModHyper cell.Modifier = cell.AttrReverse` (`1 << 5`)
- `ModCapsLock cell.Modifier = cell.AttrHidden` (`1 << 6`)
- `ModNumLock cell.Modifier = cell.AttrStrikethrough` (`1 << 7`)

### Флаги протокола клавиатуры Kitty

- `KittyModeDisambiguateEscapeCodes = 1 << 0` (1)
- `KittyModeReportEventTypes = 1 << 1` (2)
- `KittyModeReportAlternateKeys = 1 << 2` (4)
- `KittyModeReportAllKeysAsEscape = 1 << 3` (8)
- `KittyModeReportAssociatedText = 1 << 4` (16)

## Функции

- `KittyDisable() string`: Генерирует последовательность для сброса флагов протокола клавиатуры Kitty в 0.
- `KittyPopFlags(count int) string`: Генерирует CSI-последовательность для снятия `count` режимов со стека Kitty.
- `KittyPushFlags(flags int) string`: Генерирует CSI-последовательность для добавления `flags` в стек режимов Kitty.
- `KittyQuery() string`: Генерирует CSI-последовательность запроса текущих флагов протокола Kitty.
- `KittySetFlags(flags int, mode int) string`: Генерирует CSI-последовательность для установки, очистки или перезаписи флагов (`1` = перезаписать, `2` = установить/OR, `3` = очистить/AND NOT).

## Типы

### EventType

`type EventType uint8` — категория события ввода терминала:
- `EventNone EventType = iota`
- `EventKey`
- `EventMouse`
- `EventResize`
- `EventPaste`
- `EventFocus`
- `EventBlur`
- `EventKittyMode`

### Event

Унифицированное событие ввода, получаемое от драйвера терминала.

Поля:
- `Type EventType`
- `Key Key`
- `Mouse Mouse`
- `Width int`: Заполняется для `EventResize`.
- `Height int`: Заполняется для `EventResize`.
- `PasteText string`: Заполняется для `EventPaste`.
- `KittyFlags int`: Заполняется для `EventKittyMode`.

### KeyAction

`type KeyAction uint8` — физическое состояние нажатия клавиши:
- `KeyPress KeyAction = iota`
- `KeyRepeat`
- `KeyRelease`

### KeyType

`type KeyType int16` — идентификатор несимвольных или функциональных клавиш:
- Базовые и навигация: `KeyRune`, `KeyEnter`, `KeyEsc`, `KeyBackspace`, `KeyTab`, `KeyBacktab`, `KeySpace`, `KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight`, `KeyHome`, `KeyEnd`, `KeyPgUp`, `KeyPgDown`, `KeyInsert`, `KeyDelete`
- Функциональные клавиши: `KeyF1` – `KeyF35`
- Системные и клавиши блокировки: `KeyCapsLock`, `KeyScrollLock`, `KeyNumLock`, `KeyPrintScreen`, `KeyPause`, `KeyMenu`
- Цифровая клавиатура: `KeyKp0` – `KeyKp9`, `KeyKpDecimal`, `KeyKpDivide`, `KeyKpMultiply`, `KeyKpSubtract`, `KeyKpAdd`, `KeyKpEnter`, `KeyKpEqual`, `KeyKpSeparator`, `KeyKpLeft`, `KeyKpRight`, `KeyKpUp`, `KeyKpDown`, `KeyKpPageUp`, `KeyKpPageDown`, `KeyKpHome`, `KeyKpEnd`, `KeyKpInsert`, `KeyKpDelete`, `KeyKpBegin`
- Медиа-клавиши: `KeyMediaPlay`, `KeyMediaPause`, `KeyMediaPlayPause`, `KeyMediaReverse`, `KeyMediaStop`, `KeyMediaFastForward`, `KeyMediaRewind`, `KeyMediaTrackNext`, `KeyMediaTrackPrevious`, `KeyMediaRecord`, `KeyLowerVolume`, `KeyRaiseVolume`, `KeyMuteVolume`
- Клавиши-модификаторы: `KeyLeftShift`, `KeyRightShift`, `KeyLeftCtrl`, `KeyRightCtrl`, `KeyLeftAlt`, `KeyRightAlt`, `KeyLeftSuper`, `KeyRightSuper`, `KeyLeftHyper`, `KeyRightHyper`, `KeyLeftMeta`, `KeyRightMeta`, `KeyIsoLevel3Shift`, `KeyIsoLevel5Shift`

### Key

Представляет событие клавиатуры с модификаторами и действием.

Поля:
- `Type KeyType`
- `Rune rune`
- `Mod cell.Modifier`
- `Action KeyAction`
- `ShiftedKey rune`
- `BaseKey rune`
- `Text string`

Методы:
- `(k Key) HasAlt() bool`
- `(k Key) HasCapsLock() bool`
- `(k Key) HasCtrl() bool`
- `(k Key) HasHyper() bool`
- `(k Key) HasMeta() bool`
- `(k Key) HasNumLock() bool`
- `(k Key) HasShift() bool`
- `(k Key) HasSuper() bool`
- `(k Key) IsPress() bool`
- `(k Key) IsRelease() bool`
- `(k Key) IsRepeat() bool`
- `(k Key) String() string`: Возвращает человекочитаемый идентификатор (например, `"ctrl+c"`, `"alt+up"`, `"enter"`).

### MouseAction

`type MouseAction uint8`:
- `MousePress MouseAction = iota`
- `MouseRelease`
- `MouseMotion`
- `MouseDrag`

### MouseButton

`type MouseButton uint8`:
- `MouseNone MouseButton = iota`
- `MouseLeft`
- `MouseMiddle`
- `MouseRight`
- `MouseWheelUp`
- `MouseWheelDown`
- `MouseWheelLeft`
- `MouseWheelRight`

### Mouse

Представляет событие мыши с координатами и модификаторами.

Поля:
- `X int`
- `Y int`
- `Button MouseButton`
- `Action MouseAction`
- `Mod cell.Modifier`

Методы:
- `(m Mouse) HasAlt() bool`
- `(m Mouse) HasCtrl() bool`
- `(m Mouse) HasShift() bool`
- `(m Mouse) HasSuper() bool`

### Parser

Разбирает сырые байты ввода терминала в структурированные события. Содержит неэкспортируемые поля.

Конструктор:
- `NewParser() *Parser`: Создаёт новый парсер ввода.

Методы:
- `(p *Parser) KittyFlags() int`: Возвращает активные флаги протокола клавиатуры Kitty, сообщённые терминалом.
- `(p *Parser) KittySupported() bool`: Возвращает `true`, если терминал подтвердил поддержку протокола клавиатуры Kitty.
- `(p *Parser) Parse(data []byte, handler func(Event))`: Обрабатывает входящие байты и вызывает `handler` для каждого декодированного события; неполные конечные escape-последовательности сохраняются в буфере до следующего вызова.
