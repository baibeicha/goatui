package theme

import (
	"bufio"
	"strings"

	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/widgets"
)

// ColorPalette defines the core semantic colors for a theme.
type ColorPalette struct {
	Primary    cell.Color
	Secondary  cell.Color
	Background cell.Color
	Foreground cell.Color
	Success    cell.Color
	Warning    cell.Color
	Danger     cell.Color
	Info       cell.Color
	Muted      cell.Color
	Accent     cell.Color
}

// BorderConfig contains resolved border styles for windows and tables.
type BorderConfig struct {
	Name        string
	Border      style.Border
	TableBorder widgets.TableBorder
}

// Theme encapsulates semantic colors and borders.
type Theme struct {
	Name    string
	Colors  ColorPalette
	Borders BorderConfig
}

// Built-in Theme Presets
var (
	Dracula = Theme{
		Name: "Dracula",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#BD93F9"),
			Secondary:  cell.ColorHex("#6272A4"),
			Background: cell.ColorHex("#282A36"),
			Foreground: cell.ColorHex("#F8F8F2"),
			Success:    cell.ColorHex("#50FA7B"),
			Warning:    cell.ColorHex("#F1FA8C"),
			Danger:     cell.ColorHex("#FF5555"),
			Info:       cell.ColorHex("#8BE9FD"),
			Muted:      cell.ColorHex("#6272A4"),
			Accent:     cell.ColorHex("#FF79C6"),
		},
		Borders: resolveBorder("rounded"),
	}

	CatppuccinMocha = Theme{
		Name: "Catppuccin Mocha",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#CBA6F7"),
			Secondary:  cell.ColorHex("#89B4FA"),
			Background: cell.ColorHex("#1E1E2E"),
			Foreground: cell.ColorHex("#CDD6F4"),
			Success:    cell.ColorHex("#A6E3A1"),
			Warning:    cell.ColorHex("#F9E2AF"),
			Danger:     cell.ColorHex("#F38BA8"),
			Info:       cell.ColorHex("#89DCEB"),
			Muted:      cell.ColorHex("#6C7086"),
			Accent:     cell.ColorHex("#F5C2E7"),
		},
		Borders: resolveBorder("rounded"),
	}

	Nord = Theme{
		Name: "Nord",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#88C0D0"),
			Secondary:  cell.ColorHex("#81A1C1"),
			Background: cell.ColorHex("#2E3440"),
			Foreground: cell.ColorHex("#ECEFF4"),
			Success:    cell.ColorHex("#A3BE8C"),
			Warning:    cell.ColorHex("#EBCB8B"),
			Danger:     cell.ColorHex("#BF616A"),
			Info:       cell.ColorHex("#5E81AC"),
			Muted:      cell.ColorHex("#4C566A"),
			Accent:     cell.ColorHex("#B48EAD"),
		},
		Borders: resolveBorder("normal"),
	}

	Monokai = Theme{
		Name: "Monokai",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#FD971F"),
			Secondary:  cell.ColorHex("#66D9EF"),
			Background: cell.ColorHex("#272822"),
			Foreground: cell.ColorHex("#F8F8F2"),
			Success:    cell.ColorHex("#A6E22E"),
			Warning:    cell.ColorHex("#E6DB74"),
			Danger:     cell.ColorHex("#F92672"),
			Info:       cell.ColorHex("#AE81FF"),
			Muted:      cell.ColorHex("#75715E"),
			Accent:     cell.ColorHex("#E6DB74"),
		},
		Borders: resolveBorder("normal"),
	}

	SynodicDark = Theme{
		Name: "Synodic Dark",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#00E5FF"), // Electric Cyan / Brand
			Secondary:  cell.ColorHex("#3B82F6"), // Electric Blue / Accent
			Background: cell.ColorHex("#0F172A"), // Deep Slate / Dark Bg
			Foreground: cell.ColorHex("#F8FAFC"), // Bright text
			Success:    cell.ColorHex("#10B981"), // Emerald Green
			Warning:    cell.ColorHex("#F59E0B"), // Amber
			Danger:     cell.ColorHex("#F43F5E"), // Rose Red
			Info:       cell.ColorHex("#06B6D4"), // Teal
			Muted:      cell.ColorHex("#94A3B8"), // Slate gray
			Accent:     cell.ColorHex("#00E5FF"), // Electric Cyan
		},
		Borders: resolveBorder("rounded"),
	}

	GoatDark = Theme{
		Name: "Goat Dark",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#00D2FF"),
			Secondary:  cell.ColorHex("#7D56F4"),
			Background: cell.ColorHex("#16161E"),
			Foreground: cell.ColorHex("#C0CAF5"),
			Success:    cell.ColorHex("#00FF88"),
			Warning:    cell.ColorHex("#FF9900"),
			Danger:     cell.ColorHex("#FF0055"),
			Info:       cell.ColorHex("#00B4D8"),
			Muted:      cell.ColorHex("#565F89"),
			Accent:     cell.ColorHex("#FF007F"),
		},
		Borders: resolveBorder("rounded"),
	}

	Cyberpunk = Theme{
		Name: "Cyberpunk",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#FF007F"),
			Secondary:  cell.ColorHex("#00F0FF"),
			Background: cell.ColorHex("#080014"),
			Foreground: cell.ColorHex("#E0E0FF"),
			Success:    cell.ColorHex("#00FFA3"),
			Warning:    cell.ColorHex("#FFE600"),
			Danger:     cell.ColorHex("#FF003C"),
			Info:       cell.ColorHex("#00E5FF"),
			Muted:      cell.ColorHex("#5B3A70"),
			Accent:     cell.ColorHex("#FFFF00"),
		},
		Borders: resolveBorder("double"),
	}

	Matrix = Theme{
		Name: "Matrix",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#00FF66"),
			Secondary:  cell.ColorHex("#008833"),
			Background: cell.ColorHex("#001100"),
			Foreground: cell.ColorHex("#00EE44"),
			Success:    cell.ColorHex("#00FF88"),
			Warning:    cell.ColorHex("#AAFF00"),
			Danger:     cell.ColorHex("#FF2200"),
			Info:       cell.ColorHex("#00CCFF"),
			Muted:      cell.ColorHex("#005522"),
			Accent:     cell.ColorHex("#55FF99"),
		},
		Borders: resolveBorder("normal"),
	}

	Forest = Theme{
		Name: "Forest",
		Colors: ColorPalette{
			Primary:    cell.ColorHex("#73D216"),
			Secondary:  cell.ColorHex("#4E9A06"),
			Background: cell.ColorHex("#141E14"),
			Foreground: cell.ColorHex("#E4F0D0"),
			Success:    cell.ColorHex("#8AE234"),
			Warning:    cell.ColorHex("#FCE94F"),
			Danger:     cell.ColorHex("#EF2929"),
			Info:       cell.ColorHex("#729FCF"),
			Muted:      cell.ColorHex("#555753"),
			Accent:     cell.ColorHex("#AD7FA8"),
		},
		Borders: resolveBorder("rounded"),
	}
)

func resolveBorder(name string) BorderConfig {
	switch strings.ToLower(name) {
	case "normal", "box", "square":
		return BorderConfig{
			Name:        "normal",
			Border:      style.BorderNormal,
			TableBorder: widgets.TableBorderNormal,
		}
	case "thick", "heavy":
		return BorderConfig{
			Name:        "thick",
			Border:      style.BorderThick,
			TableBorder: widgets.TableBorderNormal,
		}
	case "double":
		return BorderConfig{
			Name:        "double",
			Border:      style.BorderDouble,
			TableBorder: widgets.TableBorderNormal,
		}
	case "block":
		return BorderConfig{
			Name:        "block",
			Border:      style.BorderBlock,
			TableBorder: widgets.TableBorderNormal,
		}
	case "ascii":
		return BorderConfig{
			Name:        "ascii",
			Border:      style.BorderASCII,
			TableBorder: widgets.TableBorderNormal,
		}
	case "clean":
		return BorderConfig{
			Name:        "clean",
			Border:      style.BorderNormal,
			TableBorder: widgets.TableBorderClean,
		}
	case "none":
		return BorderConfig{
			Name:        "none",
			Border:      style.Border{},
			TableBorder: widgets.TableBorderNone,
		}
	default: // "rounded"
		return BorderConfig{
			Name:        "rounded",
			Border:      style.BorderRounded,
			TableBorder: widgets.TableBorderRounded,
		}
	}
}

// ParseThemeYAML parses a clean YAML / key-value theme configuration into a Theme struct.
func ParseThemeYAML(content string) (Theme, error) {
	t := GoatDark // Base fallback
	scanner := bufio.NewScanner(strings.NewReader(content))
	currentSection := ""

	for scanner.Scan() {
		line := stripYAMLComment(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasSuffix(line, ":") {
			currentSection = strings.ToLower(strings.TrimSuffix(line, ":"))
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.ToLower(strings.TrimSpace(parts[0]))
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")

		switch currentSection {
		case "colors":
			c := cell.ColorHex(val)
			switch key {
			case "primary":
				t.Colors.Primary = c
			case "secondary":
				t.Colors.Secondary = c
			case "background", "bg":
				t.Colors.Background = c
			case "foreground", "fg":
				t.Colors.Foreground = c
			case "success":
				t.Colors.Success = c
			case "warning":
				t.Colors.Warning = c
			case "danger":
				t.Colors.Danger = c
			case "info":
				t.Colors.Info = c
			case "muted":
				t.Colors.Muted = c
			case "accent":
				t.Colors.Accent = c
			}
		case "borders":
			if key == "style" {
				t.Borders = resolveBorder(val)
			}
		default:
			if key == "name" {
				t.Name = val
			} else if key == "border" || key == "borders" {
				t.Borders = resolveBorder(val)
			}
		}
	}

	return t, scanner.Err()
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func stripYAMLComment(line string) string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return ""
	}

	inSingle := false
	inDouble := false
	colonIdx := -1

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\\' && inDouble && i+1 < len(line) {
			i++
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if ch == '#' && !inSingle && !inDouble {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return strings.TrimSpace(line[:i])
			}
		} else if ch == ':' && !inSingle && !inDouble {
			colonIdx = i
			break
		}
	}

	if colonIdx == -1 {
		return line
	}

	keyPart := line[:colonIdx+1]
	valPart := strings.TrimSpace(line[colonIdx+1:])
	if valPart == "" {
		return strings.TrimSpace(keyPart)
	}

	if valPart[0] == '"' || valPart[0] == '\'' {
		quote := valPart[0]
		for i := 1; i < len(valPart); i++ {
			if quote == '"' && valPart[i] == '\\' && i+1 < len(valPart) {
				i++
				continue
			}
			if valPart[i] == quote {
				return strings.TrimSpace(keyPart + " " + valPart[:i+1])
			}
		}
		return strings.TrimSpace(keyPart + " " + valPart)
	}

	startScan := 0
	if valPart[0] == '#' {
		if len(valPart) > 1 && isHexDigit(valPart[1]) {
			startScan = 1
			for startScan < len(valPart) && valPart[startScan] != ' ' && valPart[startScan] != '\t' {
				startScan++
			}
		} else {
			return strings.TrimSpace(keyPart)
		}
	}

	for i := startScan; i < len(valPart); i++ {
		if valPart[i] == '#' && (i == 0 || valPart[i-1] == ' ' || valPart[i-1] == '\t') {
			valPart = strings.TrimSpace(valPart[:i])
			break
		}
	}
	if valPart == "" {
		return strings.TrimSpace(keyPart)
	}
	return strings.TrimSpace(keyPart + " " + valPart)
}
