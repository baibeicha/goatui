# Пакет `validation`

Путь импорта: `github.com/baibeicha/goatui/pkg/validation`

Пакет `validation` предоставляет компонуемые правила валидации строк (`Rule`), валидаторы одиночных полей (`Validator`) и валидаторы многопольных форм (`Form`).

## Типы

### Rule

`type Rule func(val string) (bool, string)` — определяет предикат валидации строкового значения. Возвращает `(true, "")` при успехе или `(false, errorMsg)` при ошибке.

Встроенные правила:
- `Required(customMsg ...string) Rule`: Непустое значение (не только пробельные символы).
- `MinLength(min int, customMsg ...string) Rule`: Не менее `min` символов Unicode.
- `MaxLength(max int, customMsg ...string) Rule`: Не более `max` символов Unicode.
- `LengthRange(min, max int, customMsg ...string) Rule`: Длина в диапазоне `[min, max]`.
- `Alpha(customMsg ...string) Rule`: Только буквы.
- `Numeric(customMsg ...string) Rule`: Только цифры.
- `Alphanumeric(customMsg ...string) Rule`: Только буквы и цифры.
- `Email(customMsg ...string) Rule`: Корректный email-адрес.
- `URL(customMsg ...string) Rule`: Корректный HTTP/HTTPS URL.
- `IntRange(min, max int64, customMsg ...string) Rule`: Целое число в диапазоне `[min, max]`.
- `FloatRange(min, max float64, customMsg ...string) Rule`: Число с плавающей точкой в диапазоне `[min, max]`.
- `Regex(pattern string, customMsg ...string) Rule`: Соответствие регулярному выражению `pattern`.
- `TryRegex(pattern, msg string) (Rule, error)`: Компилирует `pattern` и возвращает `Rule` или ошибку.
- `Optional(rule Rule) Rule`: Считает пустые/пробельные значения валидными; непустые делегирует в `rule`.
- `Custom(fn func(val string) (bool, string)) Rule`: Оборачивает произвольную логику валидации.

### Result

Представляет результат выполнения валидации.

Поля:
- `Valid bool` (`json:"valid"`)
- `Errors []string` (`json:"errors"`)

Конструкторы и методы:
- `OK() Result`: Возвращает успешный результат.
- `Fail(msgs ...string) Result`: Возвращает результат с ошибкой.
- `(r Result) IsValid() bool`
- `(r Result) Error() string`: Возвращает первое сообщение об ошибке или `""`.
- `(r Result) FirstError() string`: Возвращает первое сообщение об ошибке или `""`.
- `(r Result) AllErrors() []string`

### Validator

Инкапсулирует цепочку правил для валидации одного поля ввода. Содержит неэкспортируемые поля.

Конструктор и методы:
- `New(rules ...Rule) *Validator`
- `(v *Validator) Add(rules ...Rule) *Validator`
- `(v *Validator) Validate(val string) Result`

### Form

Управляет декларативной валидацией нескольких именованных полей формы. Содержит неэкспортируемые поля.

Конструктор и методы:
- `NewForm() *Form`
- `(f *Form) Field(name string, rules ...Rule) *Form`
- `(f *Form) Validate(values map[string]string) FormResult`

### FormResult

Содержит результат валидации всей формы.

Поля:
- `Valid bool` (`json:"valid"`)
- `Fields map[string]Result` (`json:"fields"`)

Методы:
- `(fr FormResult) IsValid() bool`
- `(fr FormResult) FieldResult(name string) Result`
- `(fr FormResult) Error(name string) string`: Возвращает первое сообщение об ошибке для поля `name` или `""`.
