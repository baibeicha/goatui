# Package `validation`

Import path: `github.com/baibeicha/goatui/pkg/validation`

Package `validation` provides composable string validation rules (`Rule`), single-field validators (`Validator`), and multi-field form validators (`Form`).

## Types

### Rule

`type Rule func(val string) (bool, string)` — defines a validation predicate for a string value. Returns `(true, "")` if valid, or `(false, errorMsg)` if invalid.

Built-in rules:
- `Required(customMsg ...string) Rule`: Non-empty and not whitespace-only.
- `MinLength(min int, customMsg ...string) Rule`: At least `min` Unicode characters.
- `MaxLength(max int, customMsg ...string) Rule`: At most `max` Unicode characters.
- `LengthRange(min, max int, customMsg ...string) Rule`: Character length in `[min, max]`.
- `Alpha(customMsg ...string) Rule`: Letters only.
- `Numeric(customMsg ...string) Rule`: Digits only.
- `Alphanumeric(customMsg ...string) Rule`: Letters or digits only.
- `Email(customMsg ...string) Rule`: Valid email address.
- `URL(customMsg ...string) Rule`: Valid HTTP/HTTPS URL.
- `IntRange(min, max int64, customMsg ...string) Rule`: Integer in `[min, max]`.
- `FloatRange(min, max float64, customMsg ...string) Rule`: Floating-point number in `[min, max]`.
- `Regex(pattern string, customMsg ...string) Rule`: Matches `pattern`.
- `TryRegex(pattern, msg string) (Rule, error)`: Compiles `pattern` and returns a `Rule` or an error if invalid.
- `Optional(rule Rule) Rule`: Treats empty or whitespace-only values as valid; delegates non-empty values to `rule`.
- `Custom(fn func(val string) (bool, string)) Rule`: Wraps custom validation logic.

### Result

Represents the outcome of a validation execution.

Fields:
- `Valid bool` (`json:"valid"`)
- `Errors []string` (`json:"errors"`)

Constructors & methods:
- `OK() Result`: Returns a successful validation result.
- `Fail(msgs ...string) Result`: Returns a failed validation result with error messages.
- `(r Result) IsValid() bool`
- `(r Result) Error() string`: Returns the first error message, or `""` if valid.
- `(r Result) FirstError() string`: Returns the first error message, or `""` if valid.
- `(r Result) AllErrors() []string`

### Validator

Encapsulates a chain of rules for validating a single input field. Has unexported fields.

Constructor & methods:
- `New(rules ...Rule) *Validator`
- `(v *Validator) Add(rules ...Rule) *Validator`
- `(v *Validator) Validate(val string) Result`

### Form

Manages declarative validation across multiple named form fields. Has unexported fields.

Constructor & methods:
- `NewForm() *Form`
- `(f *Form) Field(name string, rules ...Rule) *Form`
- `(f *Form) Validate(values map[string]string) FormResult`

### FormResult

Holds the validation outcome for an entire form.

Fields:
- `Valid bool` (`json:"valid"`)
- `Fields map[string]Result` (`json:"fields"`)

Methods:
- `(fr FormResult) IsValid() bool`
- `(fr FormResult) FieldResult(name string) Result`
- `(fr FormResult) Error(name string) string`: Returns the first error message for `name`, or `""`.
