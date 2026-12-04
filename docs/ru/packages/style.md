# Пакет `style`

Путь импорта: `github.com/baibeicha/goatui/pkg/style`

Пакет `style` предоставляет иммутабельный fluent-конструктор `Style` для настройки цветов, модификаторов текста, рамок, отступов, выравнивания, переноса слов и прямой отрисовки в буфер, а также слияние символов псевдографики.

## Константы

Реэкспортированные константы выравнивания из `buffer`:
- `AlignLeft = buffer.AlignLeft`
- `AlignCenter = buffer.AlignCenter`
- `AlignRight = buffer.AlignRight`
- `AlignTop = buffer.AlignTop`
- `AlignMiddle = buffer.AlignMiddle`
- `AlignBottom = buffer.AlignBottom`

## Переменные

Предопределённые стили рамок (`Border`):
- `BorderNormal`: Обычная одинарная рамка (`┌─┐│└─┘`).
- `BorderRounded`: Скруглённые углы (`╭─╮│╰─╯`).
- `BorderThick`: Толстая рамка (`┏━┓┃┗━┛`).
- `BorderDouble`: Двойная рамка (`╔═╗║╚═╝`).
- `BorderASCII`: Стандартная ASCII-рамка (`+-+|+-+`).
- `BorderBlock`: Сплошные блочные символы (`█`).

## Функции

- `MergeBoxRunes(existing, incoming rune) rune`: Объединяет два пересекающихся символа псевдографики в соответствующий соединительный символ (например, `'│'` + `'─'` даёт `'┼'`).

## Типы

### Псевдонимы типов

- `AlignHorizontal = buffer.Alignment`
- `AlignVertical = buffer.VerticalAlignment`
- `Alignment = buffer.Alignment`
- `VerticalAlignment = buffer.VerticalAlignment`

### Border

Определяет символы для отрисовки прямоугольных рамок.

Поля:
- `Top rune`
- `Bottom rune`
- `Left rune`
- `Right rune`
- `TopLeft rune`
- `TopRight rune`
- `BottomLeft rune`
- `BottomRight rune`

### Style

Иммутабельный fluent-конструктор для стилизации текста и прямой отрисовки в буфер. Содержит неэкспортируемые поля.

Конструктор:
- `NewStyle() Style`: Создаёт пустой стиль по умолчанию.

Методы-конструкторы (возвращают изменённую копию `Style`):
- `Foreground(c cell.Color) Style`
- `Background(c cell.Color) Style`
- `Bold(v bool) Style`
- `Dim(v bool) Style`
- `Italic(v bool) Style`
- `Underline(v bool) Style`
- `Blink(v bool) Style`
- `Reverse(v bool) Style`
- `Hidden(v bool) Style`
- `Strikethrough(v bool) Style`
- `Border(b Border) Style`
- `BorderForeground(c cell.Color) Style`
- `BorderBackground(c cell.Color) Style`
- `Title(t string) Style`
- `Padding(top, right, bottom, left int) Style`
- `Margin(top, right, bottom, left int) Style`
- `Align(h AlignHorizontal, v AlignVertical) Style`
- `AlignHorizontal(h AlignHorizontal) Style`
- `AlignVertical(v AlignVertical) Style`
- `AlignLeft() Style`
- `AlignCenter() Style`
- `AlignRight() Style`
- `AlignTop() Style`
- `AlignMiddle() Style`
- `AlignBottom() Style`
- `WordWrap(v bool) Style`

Геттеры и отрисовка:
- `GetFg() cell.Color`
- `GetBg() cell.Color`
- `GetBorderFg() cell.Color`
- `GetBorderBg() cell.Color`
- `GetModifier() cell.Modifier`
- `GetTitle() string`
- `Draw(buf *buffer.Buffer, area buffer.Rect, text string)`: Отрисовывает стилизованный текст напрямую в `buf` в пределах `area` без промежуточных строковых аллокаций.
