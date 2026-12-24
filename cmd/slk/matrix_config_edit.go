package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// setMatrixAccounts makes names the [matrix] accounts list in
// config.toml. Like the other config savers it edits the text, so the
// rest of the file stays as written: it replaces an accounts key under
// [matrix], or adds one under the header, or adds the table at the end.
// The result must parse and read back as names, or nothing is written.
func setMatrixAccounts(configPath string, names []string) error {
	configWriteMu.Lock()
	defer configWriteMu.Unlock()

	lines, err := readConfigLines(configPath)
	if err != nil {
		return err
	}
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = tomlString(n)
	}
	out := []byte(strings.Join(withMatrixAccounts(lines, "accounts = ["+strings.Join(quoted, ", ")+"]"), "\n"))

	var probe struct {
		Matrix struct {
			Accounts []string `toml:"accounts"`
		} `toml:"matrix"`
	}
	if err := toml.Unmarshal(out, &probe); err != nil || !slices.Equal(probe.Matrix.Accounts, names) {
		return fmt.Errorf("could not update [matrix] accounts in %s; set it by hand to [%s]", configPath, strings.Join(quoted, ", "))
	}
	return writeConfigAtomic(configPath, out)
}

// withMatrixAccounts returns lines with the [matrix] table's accounts
// key set to the line value.
func withMatrixAccounts(lines []string, value string) []string {
	header := -1
	for i, l := range lines {
		if isTableHeader(l, "[matrix]") {
			header = i
			break
		}
	}
	if header < 0 {
		for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
			lines = lines[:len(lines)-1]
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		return append(lines, "[matrix]", value, "")
	}
	for i := header + 1; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "[") {
			break // the next table
		}
		rest, ok := strings.CutPrefix(t, "accounts")
		if !ok || !strings.HasPrefix(strings.TrimSpace(rest), "=") {
			continue
		}
		end := arrayEnd(lines, i)
		out := append(slices.Clone(lines[:i]), value)
		return append(out, lines[end+1:]...)
	}
	out := append(slices.Clone(lines[:header+1]), value)
	return append(out, lines[header+1:]...)
}

// isTableHeader reports whether line is the table header want, possibly
// followed by a comment.
func isTableHeader(line, want string) bool {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), want)
	if !ok {
		return false
	}
	rest = strings.TrimSpace(rest)
	return rest == "" || strings.HasPrefix(rest, "#")
}

// arrayEnd is the line on which the array value of the key on line start
// closes; a value that is not an array ends on its own line. Brackets in
// strings and comments do not count.
func arrayEnd(lines []string, start int) int {
	depth := 0
	opened := false
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if i == start {
			line = line[strings.Index(line, "=")+1:]
		}
		var quote rune // the open string's quote, or 0
		escaped := false
	scan:
		for _, r := range line {
			switch {
			case quote != 0:
				switch {
				case escaped:
					escaped = false
				case r == '\\' && quote == '"':
					escaped = true
				case r == quote:
					quote = 0
				}
			case r == '"' || r == '\'':
				quote = r
			case r == '#':
				break scan
			case r == '[':
				depth++
				opened = true
			case r == ']':
				depth--
			}
		}
		if !opened || depth <= 0 {
			return i
		}
	}
	return len(lines) - 1
}
