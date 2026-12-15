// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The pinned PHP tables use only short arrays, strings and scalar literals.
var phpTokenPattern = regexp.MustCompile(`^\s+|^//[^\n]*|^=>|^[\[\],]|^'(?:\\.|[^'\\])*'|^"(?:\\.|[^"\\])*"|^[a-zA-Z_][a-zA-Z_0-9]*|^-?[0-9]+`)

type phpParser struct{ source string }

func (p *phpParser) token() string {
	for p.source != "" {
		token := phpTokenPattern.FindString(p.source)
		if token == "" {
			panic(fmt.Errorf("unsupported PHP table syntax near %.40q", p.source))
		}
		p.source = p.source[len(token):]
		if strings.TrimSpace(token) != "" && !strings.HasPrefix(token, "//") {
			return token
		}
	}
	panic(fmt.Errorf("unexpected end of PHP table"))
}

func (p *phpParser) value(token string) any {
	switch token {
	case "[":
		return p.array()
	case "null":
		return nil
	case "true":
		return true
	case "false":
		return false
	}
	switch token[0] {
	case '\'':
		// PHP preserves all other backslash sequences in single-quoted strings.
		return strings.NewReplacer(`\\`, `\`, `\'`, `'`).Replace(token[1 : len(token)-1])
	case '"':
		s, err := strconv.Unquote(token)
		must(err)
		return s
	}
	n, err := strconv.Atoi(token)
	must(err)
	return n
}

func (p *phpParser) array() any {
	list := []any{}
	pairs := map[string]any{}
	for token := p.token(); token != "]"; token = p.token() {
		val := p.value(token)
		next := p.token()
		if next == "=>" {
			key, ok := val.(string)
			if !ok || len(list) != 0 {
				panic(fmt.Errorf("invalid PHP table key: %v", val))
			}
			pairs[key] = p.value(p.token())
			next = p.token()
		} else {
			if len(pairs) != 0 {
				panic(fmt.Errorf("mixed PHP table keys"))
			}
			list = append(list, val)
		}
		switch next {
		case ",":
		case "]":
			if len(pairs) != 0 {
				return pairs
			}
			return list
		default:
			panic(fmt.Errorf("unexpected PHP token %q", next))
		}
	}
	if len(pairs) != 0 {
		return pairs
	}
	return list
}

func phpTable(source, start, assignment string) any {
	_, rest, found := strings.Cut(source, start)
	if !found {
		panic(fmt.Errorf("missing PHP table %q", start))
	}
	_, rest, found = strings.Cut(rest, assignment)
	if !found {
		panic(fmt.Errorf("missing PHP array for %q", start))
	}
	return (&phpParser{source: rest}).array()
}
