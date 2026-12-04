# Пакет `layout`

Путь импорта: `github.com/baibeicha/goatui/pkg/layout`

Пакет `layout` предоставляет решатель разбиения прямоугольных областей на строки и столбцы на основе ограничений (constraints).

## Функции

- `Split(area buffer.Rect, dir Direction, constraints ...Constraint) []buffer.Rect`: Делит `area` вдоль оси `dir` согласно `constraints`.
- `SplitHorizontal(area buffer.Rect, constraints ...Constraint) []buffer.Rect`: Делит `area` на столбцы (слева направо).
- `SplitVertical(area buffer.Rect, constraints ...Constraint) []buffer.Rect`: Делит `area` на строки (сверху вниз).
- `SplitInto(area buffer.Rect, dir Direction, constraints []Constraint, dst []buffer.Rect) []buffer.Rect`: Делит `area` на месте в `dst`, исключая аллокации в куче при переиспользовании `dst`.

## Типы

### Direction

`type Direction uint8` — задаёт ось разбиения макета.

Константы:
- `Horizontal Direction = iota`: Разбиение на столбцы рядом друг с другом.
- `Vertical`: Разбиение на строки сверху вниз.

### ConstraintType

`type ConstraintType uint8` — определяет правило расчёта размера элемента.

Константы:
- `TypeFixed ConstraintType = iota`
- `TypePercent`
- `TypeFlex`
- `TypeMin`
- `TypeMax`
- `TypeRatio`
- `TypeFlexMin`
- `TypeFlexBounded`

### Constraint

Представляет ограничение размера при разбиении макета.

Поля:
- `Type ConstraintType`
- `Val int`
- `Val2 int`
- `Val3 int`

Конструкторы:
- `Fixed(size int) Constraint`: Выделяет точное количество ячеек.
- `Percent(pct int) Constraint`: Выделяет процент (`0..100`) от общей доступной длины.
- `Ratio(num, den int) Constraint`: Выделяет долю (`num / den`) от доступной длины.
- `Min(minSize int) Constraint`: Гарантирует не менее `minSize` ячеек, если позволяет место.
- `Max(maxSize int) Constraint`: Ограничивает размер элемента не более `maxSize` ячеек.
- `Flex(factor int) Constraint`: Распределяет пространство пропорционально весу `factor` относительно других `Flex`-элементов.
- `FlexMin(minSize int) Constraint`: Участвует в flex-распределении с весом `1`, гарантируя минимум `minSize` ячеек.
- `FlexBounded(minSize, maxSize, flex int) Constraint`: Участвует в flex-распределении с весом `flex` с ограничением в диапазоне `[minSize, maxSize]`.
