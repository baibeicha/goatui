# Package `driver`

Import path: `github.com/baibeicha/goatui/pkg/driver`

Package `driver` defines the OS terminal driver interface, configuration options, and emergency teardown hooks.

## Functions

- `RegisterTeardown(fn func())`: Registers a cleanup hook guaranteed to execute on emergency shutdown.
- `TearDown()`: Executes all registered cleanup hooks and flushes standard terminal restore sequences.

## Types

### Driver

`type Driver interface` — defines the contract for OS terminal interactions and event streams.

Methods:
- `Init() error`: Configures the terminal into raw mode and enables the alternate screen buffer.
- `Close() error`: Restores the terminal to its original state and shows the cursor.
- `Size() (width, height int, err error)`: Returns the current terminal dimensions in columns and rows.
- `Events() <-chan input.Event`: Returns a read-only channel of parsed input events.
- `Writer() io.Writer`: Returns the output stream where rendered frames are flushed.
- `Flush() error`: Commits all buffered output bytes directly to the OS terminal stream.

Constructor:
- `NewDriver(opts ...DriverOption) (Driver, error)`: Creates an OS terminal driver for the current platform (Windows or Unix).

### DriverConfig

Holds runtime configuration for the OS terminal driver.

Fields:
- `KittyFlags int`: Kitty Keyboard Protocol flags to push (default: `input.KittyModeDisambiguateEscapeCodes`).
- `DisableKitty bool`: Whether to disable Kitty Keyboard Protocol negotiation.

Constructor:
- `DefaultDriverConfig() DriverConfig`: Returns the default driver configuration with Kitty Keyboard Protocol enabled.

### DriverOption

`type DriverOption func(*DriverConfig)` — configures terminal driver behavior.

Options:
- `WithKittyFlags(flags int) DriverOption`: Sets the Kitty Keyboard Protocol flags to push on initialization.
- `WithoutKittyKeyboard() DriverOption`: Disables pushing Kitty Keyboard Protocol escape sequences.
