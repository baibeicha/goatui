# Пакет `cell`

Путь импорта: `github.com/baibeicha/goatui/pkg/core/cell`

Пакет `cell` определяет 16-байтовую структуру ячейки терминала (выровненную под кэш-линию), модели цвета (Default, ANSI 16, ANSI 256, 24-bit RGB) и битовые флаги стилей текста.

## Константы

- `ClusterFlag rune = 1 << 30`: Устанавливается в `Cell.Rune`, когда поле `Rune` содержит индекс в таблице графемных кластеров буфера вместо одиночной кодовой точки Unicode.

### ColorType

`type ColorType uint8` — определяет формат представления цвета.

- `ColorDefault ColorType = 0`
- `ColorANSI16 ColorType = 1`
- `ColorANSI256 ColorType = 2`
- `ColorRGB ColorType = 3`

### Modifier

`type Modifier uint8` — битовая маска атрибутов стиля текста.

- `AttrNone Modifier = 0`
- `AttrBold Modifier = 1 << 0`
- `AttrDim Modifier = 1 << 1`
- `AttrItalic Modifier = 1 << 2`
- `AttrUnderline Modifier = 1 << 3`
- `AttrBlink Modifier = 1 << 4`
- `AttrReverse Modifier = 1 << 5`
- `AttrHidden Modifier = 1 << 6`
- `AttrStrikethrough Modifier = 1 << 7`

## Переменные

### Стандартные цвета ANSI

16 предопределённых стандартных цветов ANSI (`Color`):
- `Black = ANSI16(0)`
- `Red = ANSI16(1)`
- `Green = ANSI16(2)`
- `Yellow = ANSI16(3)`
- `Blue = ANSI16(4)`
- `Magenta = ANSI16(5)`
- `Cyan = ANSI16(6)`
- `White = ANSI16(7)`
- `BrightBlack = ANSI16(8)` (серый)
- `BrightRed = ANSI16(9)`
- `BrightGreen = ANSI16(10)`
- `BrightYellow = ANSI16(11)`
- `BrightBlue = ANSI16(12)`
- `BrightMagenta = ANSI16(13)`
- `BrightCyan = ANSI16(14)`
- `BrightWhite = ANSI16(15)`

### BlankCell

- `BlankCell Cell`: Пустая ячейка по умолчанию (`Rune: ' '`, `Width: 1`, `Modifier: AttrNone`, `FgType: ColorDefault`, `BgType: ColorDefault`).

## Типы

### Cell

16-байтовая структура, представляющая одну ячейку сетки терминала. Четыре экземпляра `Cell` помещаются в одну 64-байтовую кэш-линию L1 процессора.

Поля:
- `Rune rune`: Кодовая точка Unicode или индекс кластера (если установлен `ClusterFlag`).
- `Width uint8`: Визуальная ширина ячейки (`0` — продолжение широкого символа, `1` — обычная, `2` — широкая).
- `Modifier Modifier`: Битовая маска атрибутов стиля.
- `FgType ColorType`: Модель цвета текста.
- `BgType ColorType`: Модель цвета фона.
- `Fg uint32`: Значение цвета текста (`0x00RRGGBB` для `ColorRGB` или индекс палитры `0..255`).
- `Bg uint32`: Значение цвета фона (`0x00RRGGBB` для `ColorRGB` или индекс палитры `0..255`).

Функции и методы:
- `NewCell(r rune, width uint8) Cell`: Создаёт ячейку с указанной руной и визуальной шириной, цветами по умолчанию и без модификаторов.
- `(c Cell) ClusterID() uint32`: Возвращает индекс в таблице кластеров, если ячейка представляет графемный кластер.
- `(c Cell) Equal(other Cell) bool`: Возвращает `true`, если две ячейки идентичны по содержимому и стилю.
- `(c Cell) IsCluster() bool`: Возвращает `true`, если ячейка ссылается на интернированный многорунный графемный кластер.
- `(c *Cell) Reset()`: Сбрасывает ячейку в состояние `BlankCell`.

### Color

Представляет цвет текста или фона терминала.

Поля:
- `Type ColorType`: Модель цвета.
- `Value uint32`: `0x00RRGGBB` для `ColorRGB`; `0..255` для палитр ANSI.

Конструкторы:
- `DefaultColor() Color`: Возвращает цвет терминала по умолчанию.
- `ANSI16(idx uint8) Color`: Возвращает стандартный 16-цветный цвет ANSI (`0..15`).
- `Color16(idx uint8) Color`: Псевдоним для `ANSI16`.
- `ANSI256(idx uint8) Color`: Возвращает цвет из расширенной 256-цветной палитры (`0..255`).
- `Color256(idx uint8) Color`: Псевдоним для `ANSI256`.
- `RGB(r, g, b uint8) Color`: Возвращает 24-битный цвет TrueColor RGB.
- `ColorHex(s string) Color`: Разбирает hex-строку (`"#FF55AA"`, `"FF55AA"`, `"#F5A"` или `"F5A"`) без аллокаций в куче.

Методы:
- `(c Color) R() uint8`: Возвращает красный компонент RGB-цвета.
- `(c Color) G() uint8`: Возвращает зелёный компонент RGB-цвета.
- `(c Color) B() uint8`: Возвращает синий компонент RGB-цвета.
- `(c Color) IsDefault() bool`: Возвращает `true`, если цвет имеет тип `ColorDefault`.
- `(c Color) To16() Color`: Преобразует любой цвет в ближайший из 16 стандартных цветов ANSI по евклидову расстоянию в RGB.
- `(c Color) To256() Color`: Преобразует TrueColor RGB в ближайший индекс 256-цветной палитры ANSI.

### Методы Modifier

- `(m *Modifier) Add(attr Modifier)`: Устанавливает указанный флаг(и) атрибута.
- `(m Modifier) Has(attr Modifier) bool`: Возвращает `true`, если `m` содержит `attr`.
- `(m *Modifier) Remove(attr Modifier)`: Снимает указанный флаг(и) атрибута.
