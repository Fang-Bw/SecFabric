package flocks

import (
	"regexp"
	"strings"
)

// pythonText masks comments and quoted documentation without changing offsets
// or line breaks. The code-only form also masks ordinary string literals, so a
// call name inside a string cannot be mistaken for executable Python syntax.
// It deliberately does not interpret or execute any Python expressions.
func pythonText(source string, codeOnly bool) string {
	out := []byte(source)
	for i := 0; i < len(source); {
		switch source[i] {
		case '#':
			end := i
			for end < len(source) && source[end] != '\n' {
				end++
			}
			mask(out, i, end)
			i = end
		case '\'', '"':
			end, triple := pythonStringEnd(source, i)
			if triple || codeOnly {
				mask(out, i, end)
			}
			i = end
		default:
			i++
		}
	}
	return string(out)
}

func pythonStringEnd(source string, start int) (int, bool) {
	quote := source[start]
	triple := start+2 < len(source) && source[start+1] == quote && source[start+2] == quote
	width := 1
	if triple {
		width = 3
	}
	for i := start + width; i < len(source); i++ {
		if source[i] == '\\' {
			i++
			continue
		}
		if source[i] != quote {
			continue
		}
		if !triple {
			return i + 1, false
		}
		if i+2 < len(source) && source[i+1] == quote && source[i+2] == quote {
			return i + 3, true
		}
	}
	return len(source), triple
}

func mask(out []byte, start, end int) {
	for i := start; i < end; i++ {
		if out[i] != '\n' && out[i] != '\r' {
			out[i] = ' '
		}
	}
}

var functionRE = regexp.MustCompile(`(?m)^(?:async )?def [a-zA-Z_][a-zA-Z0-9_]*\(`)
var assignmentRE = regexp.MustCompile(`(?m)^[ \t]*([a-zA-Z_][a-zA-Z0-9_]*)[ \t]*([+*/%&|^-]?=)[ \t]*([^\n]*)$`)
var parameterAliasRE = regexp.MustCompile(`^(?:params\[['"]([a-zA-Z0-9_]+)['"]\]|cfg\.([a-zA-Z0-9_]+)|params\.get\(['"]([a-zA-Z0-9_]+)['"],\s*['"]['"]\))$`)

func functionPrefix(source string) string {
	matches := functionRE.FindAllStringIndex(pythonText(source, true), -1)
	if len(matches) > 0 {
		return source[matches[len(matches)-1][0]:]
	}
	return source
}

func localAliases(prefix string, constants map[string]string) map[string]string {
	aliases := map[string]string{}
	for key, value := range constants {
		aliases[key] = value
	}
	for _, assignment := range assignmentRE.FindAllStringSubmatch(functionPrefix(prefix), -1) {
		key, value := assignment[1], strings.TrimSpace(assignment[3])
		delete(aliases, key)
		if assignment[2] != "=" {
			continue
		}
		match := parameterAliasRE.FindStringSubmatch(value)
		if len(match) == 0 {
			continue
		}
		for _, name := range match[1:] {
			if name != "" {
				aliases[key] = "{" + name + "}"
				break
			}
		}
	}
	return aliases
}

func stringDictionaryEntries(source string) map[string]string {
	entries := map[string]string{}
	re := regexp.MustCompile(`(?m)^[ \t]*["']([a-zA-Z0-9_]+)["']:[ \t]*(["'][^\n]*)$`)
	for _, match := range re.FindAllStringSubmatch(pythonText(source, false), -1) {
		expression := strings.TrimSuffix(strings.TrimSpace(match[2]), ",")
		value, ok := stringLiteral(expression)
		if ok {
			entries[match[1]] = value
		}
	}
	return entries
}
