# Package `input`

Import path: `github.com/baibeicha/goatui/pkg/driver/input`

Package `input` provides unified terminal input event types (keyboard, mouse, resize, paste, focus, Kitty keyboard protocol) and an ANSI/VT escape sequence parser.

## Constants

### Modifier Flags

Mapped to `cell.Modifier` bits:
- `ModCtrl cell.Modifier = cell.AttrBold` (`1 << 0`)
- `ModAlt cell.Modifier = cell.AttrDim` (`1 << 1`)
- `ModSuper cell.Modifier = cell.AttrItalic` (`1 << 2`)
- `ModShift cell.Modifier = cell.AttrUnderline` (`1 << 3`)
- `ModMeta cell.Modifier = cell.AttrBlink` (`1 << 4`)
- `ModHyper cell.Modifier = cell.AttrReverse` (`1 << 5`)
- `ModCapsLock cell.Modifier = cell.AttrHidden` (`1 << 6`)
- `ModNumLock cell.Modifier = cell.AttrStrikethrough` (`1 << 7`)

### Kitty Keyboard Protocol Flags

- `KittyModeDisambiguateEscapeCodes = 1 << 0` (1)
- `KittyModeReportEventTypes = 1 << 1` (2)
- `KittyModeReportAlternateKeys = 1 << 2` (4)
- `KittyModeReportAllKeysAsEscape = 1 << 3` (8)
- `KittyModeReportAssociatedText = 1 << 4` (16)

## Functions

- `KittyDisable() string`: Generates the sequence to pop modes and reset Kitty keyboard protocol flags to 0.
- `KittyPopFlags(count int) string`: Generates the CSI sequence to pop `count` modes from the Kitty keyboard mode stack.
- `KittyPushFlags(flags int) string`: Generates the CSI sequence to push `flags` onto the Kitty keyboard mode stack.
- `KittyQuery() string`: Generates the CSI sequence to query current Kitty keyboard protocol flags.
- `KittySetFlags(flags int, mode int) string`: Generates the CSI sequence to set, clear, or overwrite Kitty keyboard mode flags (`1` = overwrite, `2` = set/OR, `3` = clear/AND NOT).

## Types

### EventType

`type EventType uint8` — category of terminal input event:
- `EventNone EventType = iota`
- `EventKey`
- `EventMouse`
- `EventResize`
- `EventPaste`
- `EventFocus`
- `EventBlur`
- `EventKittyMode`

### Event

Unified input event received from the terminal driver.

Fields:
- `Type EventType`
- `Key Key`
- `Mouse Mouse`
- `Width int`: Populated for `EventResize`.
- `Height int`: Populated for `EventResize`.
- `PasteText string`: Populated for `EventPaste`.
- `KittyFlags int`: Populated for `EventKittyMode`.

### KeyAction

`type KeyAction uint8` — physical keyboard interaction state:
- `KeyPress KeyAction = iota`
- `KeyRepeat`
- `KeyRelease`

### KeyType

`type KeyType int16` — identifies non-character or functional keys:
- Basic & navigation: `KeyRune`, `KeyEnter`, `KeyEsc`, `KeyBackspace`, `KeyTab`, `KeyBacktab`, `KeySpace`, `KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight`, `KeyHome`, `KeyEnd`, `KeyPgUp`, `KeyPgDown`, `KeyInsert`, `KeyDelete`
- Function keys: `KeyF1` through `KeyF35`
- System & lock keys: `KeyCapsLock`, `KeyScrollLock`, `KeyNumLock`, `KeyPrintScreen`, `KeyPause`, `KeyMenu`
- Keypad keys: `KeyKp0` through `KeyKp9`, `KeyKpDecimal`, `KeyKpDivide`, `KeyKpMultiply`, `KeyKpSubtract`, `KeyKpAdd`, `KeyKpEnter`, `KeyKpEqual`, `KeyKpSeparator`, `KeyKpLeft`, `KeyKpRight`, `KeyKpUp`, `KeyKpDown`, `KeyKpPageUp`, `KeyKpPageDown`, `KeyKpHome`, `KeyKpEnd`, `KeyKpInsert`, `KeyKpDelete`, `KeyKpBegin`
- Media keys: `KeyMediaPlay`, `KeyMediaPause`, `KeyMediaPlayPause`, `KeyMediaReverse`, `KeyMediaStop`, `KeyMediaFastForward`, `KeyMediaRewind`, `KeyMediaTrackNext`, `KeyMediaTrackPrevious`, `KeyMediaRecord`, `KeyLowerVolume`, `KeyRaiseVolume`, `KeyMuteVolume`
- Modifier keys: `KeyLeftShift`, `KeyRightShift`, `KeyLeftCtrl`, `KeyRightCtrl`, `KeyLeftAlt`, `KeyRightAlt`, `KeyLeftSuper`, `KeyRightSuper`, `KeyLeftHyper`, `KeyRightHyper`, `KeyLeftMeta`, `KeyRightMeta`, `KeyIsoLevel3Shift`, `KeyIsoLevel5Shift`

### Key

Represents a keyboard event with modifiers and action.

Fields:
- `Type KeyType`
- `Rune rune`
- `Mod cell.Modifier`
- `Action KeyAction`
- `ShiftedKey rune`
- `BaseKey rune`
- `Text string`

Methods:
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
- `(k Key) String() string`: Returns a human-readable identifier (e.g. `"ctrl+c"`, `"alt+up"`, `"enter"`).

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

Represents a mouse event with coordinates and modifiers.

Fields:
- `X int`
- `Y int`
- `Button MouseButton`
- `Action MouseAction`
- `Mod cell.Modifier`

Methods:
- `(m Mouse) HasAlt() bool`
- `(m Mouse) HasCtrl() bool`
- `(m Mouse) HasShift() bool`
- `(m Mouse) HasSuper() bool`

### Parser

Parses raw terminal input bytes into structured events. Has unexported fields.

Constructor:
- `NewParser() *Parser`: Creates a new input parser.

Methods:
- `(p *Parser) KittyFlags() int`: Returns the active Kitty Keyboard Protocol flags reported by the terminal.
- `(p *Parser) KittySupported() bool`: Returns `true` if the terminal has confirmed Kitty Keyboard Protocol support.
- `(p *Parser) Parse(data []byte, handler func(Event))`: Processes incoming bytes and invokes `handler` for each decoded event; incomplete trailing escape sequences are retained for the next call.
