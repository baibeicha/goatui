# Пакет `buffer`

Путь импорта: `github.com/baibeicha/goatui/pkg/core/buffer`

Пакет `buffer` предоставляет 2D-сетку ячеек терминала (`Buffer`), геометрию прямоугольников (`Rect`), вычисление визуальной ширины символов Unicode, выравнивание текста, интернирование графемных кластеров, отсечение (clipping), отложенные оверлеи и передачу графических команд терминала.

## Функции

- `RuneWidth(r rune) int`: Возвращает ширину отображения руны `r` в ячейках терминала (`0` для комбинирующих символов, `1` для обычных, `2` для широких восточноазиатских символов и эмодзи).
- `StringWidth(s string) int`: Возвращает общую визуальную ширину UTF-8 строки в ячейках, учитывая многорунные графемные кластеры (ZWJ-последовательности, комбинирующие знаки, модификаторы тона кожи) как один визуальный глиф.

## Типы

### Alignment

`type Alignment uint8` — горизонтальное выравнивание текста.

Константы:
- `AlignLeft Alignment = iota`
- `AlignCenter`
- `AlignRight`

### VerticalAlignment

`type VerticalAlignment uint8` — вертикальное выравнивание текста.

Константы:
- `AlignTop VerticalAlignment = iota`
- `AlignMiddle`
- `AlignBottom`

### Rect

2D целочисленный прямоугольник в экранных координатах терминала.

Поля:
- `X int`
- `Y int`
- `Width int`
- `Height int`

Конструкторы и методы:
- `NewRect(x, y, w, h int) Rect`: Создаёт `Rect` с заданными позицией и размером.
- `(r Rect) Area() int`: Возвращает количество ячеек в прямоугольнике.
- `(r Rect) Bottom() int`: Возвращает нижнюю границу (`Y + Height`).
- `(r Rect) Clamp(x, y int) (int, int)`: Ограничивает координаты `(x, y)` границами прямоугольника.
- `(r Rect) Contains(x, y int) bool`: Возвращает `true`, если `(x, y)` находится внутри прямоугольника.
- `(r Rect) Inset(dx, dy int) Rect`: Уменьшает (или расширяет при отрицательных значениях) прямоугольник по горизонтали и вертикали.
- `(r Rect) Intersection(other Rect) Rect`: Возвращает прямоугольник пересечения `r` и `other`.
- `(r Rect) IsEmpty() bool`: Возвращает `true`, если `Width <= 0` или `Height <= 0`.
- `(r Rect) Right() int`: Возвращает правую границу (`X + Width`).
- `(r Rect) Union(other Rect) Rect`: Возвращает наименьший прямоугольник, содержащий `r` и `other`.

### GraphicCommand

Представляет сырую графическую команду терминала (Sixel, Kitty, iTerm2), привязанную к координатам `(X, Y)` размером `Width x Height` ячеек.

Поля:
- `X int`
- `Y int`
- `Width int`
- `Height int`
- `Payload []byte`

### OverlayFunc

`type OverlayFunc func(buf *Buffer)` — функция отложенной отрисовки для верхнего слоя UI (всплывающие окна, выпадающие списки, подсказки).

### Buffer

2D-сетка ячеек терминала, хранящаяся в виде непрерывного 1D-среза для локальности кэша. Содержит неэкспортируемые поля.

Конструктор:
- `NewBuffer(width, height int) *Buffer`: Выделяет новый `Buffer` заданного размера.

Размеры и границы:
- `(b *Buffer) Area() Rect`: Возвращает ограничивающий прямоугольник буфера.
- `(b *Buffer) Width() int`: Возвращает ширину буфера в столбцах.
- `(b *Buffer) Height() int`: Возвращает высоту буфера в строках.
- `(b *Buffer) InBounds(x, y int) bool`: Возвращает `true`, если `(x, y)` находится в границах буфера.
- `(b *Buffer) Index(x, y int) int`: Вычисляет индекс в 1D-срезе для `(x, y)`. Перед вызовом следует проверить `InBounds`.
- `(b *Buffer) Resize(width, height int)`: Изменяет размер буфера, переиспользуя существующую ёмкость среза при уменьшении/совпадении.

Доступ к ячейкам и отрисовка:
- `(b *Buffer) Cell(x, y int) *cell.Cell`: Возвращает указатель на ячейку `(x, y)` или `nil` при выходе за границы.
- `(b *Buffer) Cells() []cell.Cell`: Возвращает базовый плоский срез ячеек.
- `(b *Buffer) Set(x, y int, c cell.Cell)`: Записывает ячейку в `(x, y)`, если она в пределах границ и области отсечения.
- `(b *Buffer) SetRune(x, y int, r rune, fg, bg cell.Color, mod cell.Modifier)`: Записывает руну в `(x, y)` с указанными цветами и модификаторами.
- `(b *Buffer) SetCluster(x, y int, cluster string, fg, bg cell.Color, mod cell.Modifier)`: Записывает графемный кластер в `(x, y)`. Однорунные строки записываются напрямую через `SetRune`.
- `(b *Buffer) SetString(x, y int, s string, fg, bg cell.Color, mod cell.Modifier) int`: Рисует UTF-8 строку горизонтально начиная с `(x, y)` с обрезкой по ширине буфера. Возвращает следующую координату X.
- `(b *Buffer) SetStringAligned(area Rect, s string, align Alignment, fg, bg cell.Color, mod cell.Modifier) int`: Рисует одну строку текста с горизонтальным выравниванием внутри `area`, обрезкой и опциональным многоточием. Возвращает конечную координату X.
- `(b *Buffer) DrawAlignedText(area Rect, s string, hAlign Alignment, vAlign VerticalAlignment, fg, bg cell.Color, mod cell.Modifier)`: Рисует многострочный текст с горизонтальным и вертикальным выравниванием внутри `area`.
- `(b *Buffer) Fill(rect Rect, c cell.Cell)`: Заполняет `rect` ячейкой `c`.
- `(b *Buffer) Clear(rect Rect)`: Очищает `rect`, заполняя его `BlankCell`.
- `(b *Buffer) Reset()`: Восстанавливает все ячейки до `BlankCell` и сбрасывает оверлеи, таблицу кластеров, графические якоря и флаги изменённых строк.
- `(b *Buffer) ResetGen() uint64`: Возвращает монотонный счётчик, увеличивающийся при каждом `Reset`.

Отсечение (Clipping):
- `(b *Buffer) ClipRect() *Rect`: Возвращает текущий прямоугольник отсечения или `nil`.
- `(b *Buffer) SetClip(r Rect)`: Устанавливает активный прямоугольник отсечения.
- `(b *Buffer) ResetClip()`: Сбрасывает прямоугольник отсечения.

Графемные кластеры:
- `(b *Buffer) Cluster(id uint32) string`: Возвращает строку многорунного графемного кластера по `id`.
- `(b *Buffer) Clusters() []string`: Возвращает таблицу интернированных графемных кластеров текущего состояния буфера.
- `(b *Buffer) CopyClustersFrom(src *Buffer)`: Копирует таблицу графемных кластеров из `src` в `b` с переиспользованием памяти.
- `(b *Buffer) CopyFrom(src *Buffer)`: Копирует все ячейки из другого буфера с идентичными размерами.

Отслеживание изменений, оверлеи и графика:
- `(b *Buffer) IsRowDirty(y int) bool`: Возвращает `true`, если строка `y` была изменена с момента последнего `ClearDirty`, `Reset` или `Resize`.
- `(b *Buffer) MarkRowDirty(y int)`: Помечает строку `y` как изменённую.
- `(b *Buffer) ClearDirty()`: Сбрасывает все флаги изменённых строк без аллокаций.
- `(b *Buffer) AddOverlay(fn OverlayFunc)`: Добавляет функцию отрисовки оверлея в очередь.
- `(b *Buffer) HasOverlays() bool`: Возвращает `true`, если в очереди есть функции оверлеев.
- `(b *Buffer) RenderOverlays()`: Выполняет все функции оверлеев по порядку поверх обычных ячеек, игнорируя активное отсечение.
- `(b *Buffer) AddGraphic(cmd GraphicCommand)`: Добавляет сырую графическую команду терминала в очередь кадра.
- `(b *Buffer) Graphics() []GraphicCommand`: Возвращает список графических команд текущего кадра.
