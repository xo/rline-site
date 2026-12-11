package main

import (
	"fmt"
	"strings"
	"unicode"
)

// keyNames are the names of the keys that are not text, by what the
// terminal sends for them.
var keyNames = map[string]string{
	"\t":      "Tab",
	"\r":      "Enter",
	"\n":      "Ctrl-J",
	"\x7f":    "Backspace",
	"\x1b":    "Escape",
	"\x1b[A":  "Up",
	"\x1b[B":  "Down",
	"\x1b[C":  "Right",
	"\x1b[D":  "Left",
	"\x1b[H":  "Home",
	"\x1b[F":  "End",
	"\x1b[Z":  "Shift-Tab",
	"\x1b[3~": "Delete",
}

// describe returns the keys of the steps in words, one item for each step
// that types, such as "types `sel`, then presses Tab". A step with Say gives
// Say. The transcript of a recording shows the items (D12).
func describe(steps []Step) ([]string, error) {
	var out []string
	for i, step := range steps {
		switch {
		case step.Say != "" && (step.Type != "" || step.Keys != ""):
			out = append(out, step.Say)
		case step.Say != "":
			return nil, fmt.Errorf("step %d: say goes with type or keys", i+1)
		case step.Type != "":
			out = append(out, fmt.Sprintf("types `%s`, then presses Enter", step.Type))
		case step.Keys != "":
			s, err := unquote(step.Keys)
			if err != nil {
				return nil, fmt.Errorf("step %d: %w", i+1, err)
			}
			out = append(out, keysInWords(s))
		}
	}
	return out, nil
}

// keysInWords says what the keys of s are: the text that they type, and the
// names of the other keys.
func keysInWords(s string) string {
	var parts []string
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			parts = append(parts, fmt.Sprintf("types `%s`", text.String()))
			text.Reset()
		}
	}
	for _, k := range splitKeys(s) {
		name, ok := keyNames[k]
		switch {
		case ok:
		case len(k) == 1 && k[0] < 0x20:
			name = "Ctrl-" + string(rune(k[0]+'@'))
		case strings.HasPrefix(k, "\x1b"):
			name = fmt.Sprintf("the key that sends %q", k)
		case unicode.IsPrint([]rune(k)[0]):
			text.WriteString(k)
			continue
		default:
			name = fmt.Sprintf("the key that sends %q", k)
		}
		flush()
		parts = append(parts, "presses "+name)
	}
	flush()
	return joinWords(parts)
}

// joinWords joins the parts with commas, and "then" before the last one.
func joinWords(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + ", then " + parts[len(parts)-1]
}
