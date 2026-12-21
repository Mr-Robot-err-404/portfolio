package writing

import (
	"bytes"
	"fmt"
	"html"
	"slices"
	"strings"
	"unicode"
)

const (
	None int = iota
	Function
	Keyword
	Type
	Number
	Comment
	Constant
	String
	Miscellaneous
)

var Keywords = []string{"return", "if", "do", "struct", "for", "range", "switch", "enum", "case"}
var Misc = []rune{'+', ':', ';', '{', '}', '[', ']', '|', '&', '=', '-', '/', '*', '>', '<', ',', '.', '^'}

func HighlightOdin(block string) []byte {
	buf := bytes.Buffer{}
	chunk := strings.Builder{}
	category := None

	for i, r := range block {
		// NOTE: comment, misc pass
		switch {
		case r == '/':
			if block[i:i+2] == "//" {
				flush(&buf, &chunk, &category, Comment)
			}

		case slices.Contains(Misc, r):
			if category == None || category == Number {
				flush(&buf, &chunk, &category, Miscellaneous)
			}
			chunk.WriteRune(r)
			continue

		case category == Miscellaneous:
			flush(&buf, &chunk, &category, None)
		}

		// NOTE: main pass
		switch {
		case unicode.IsUpper(r):
			if category == None {
				flush(&buf, &chunk, &category, Type)
			}

		case unicode.IsNumber(r):
			if category == None {
				flush(&buf, &chunk, &category, Number)
			}

		case r == 'u' && unicode.IsNumber(peak(block, i)) || r == 'i' && unicode.IsNumber(peak(block, i)):
			flush(&buf, &chunk, &category, Type)

		case unicode.IsLetter(r):
			if category != None {
				chunk.WriteRune(r)
				continue
			}
			switch {
			case slices.Contains(Keywords, word(block[i:], ' ')):
				flush(&buf, &chunk, &category, Keyword)

			case slices.Contains(Keywords, word(block[i:], '\n')):
				flush(&buf, &chunk, &category, Keyword)

			case word(block[i:], '(') == "proc" && isPrevious(block, i, ' '):
				flush(&buf, &chunk, &category, Keyword)

			case word(block[i:], ']') == "dynamic" && isPrevious(block, i, '['):
				flush(&buf, &chunk, &category, Keyword)

			default:
				str := word(block[i:], '(')
				switch {
				case len(str) == 0 || strings.Contains(str, "\n"):
				case !strings.Contains(str, " ") || strings.Contains(str, " :: "):
					flush(&buf, &chunk, &category, Function)
				}
			}

		case r == ' ' || r == ',' || r == '(' || r == ')':
			if category != Comment {
				flush(&buf, &chunk, &category, None)
			}

		case r == '\n':
			flush(&buf, &chunk, &category, None)

		case r == ']':
			if category == Keyword {
				flush(&buf, &chunk, &category, None)
			}
		}
		chunk.WriteRune(r)
	}
	appendCode(&buf, chunk.String(), category)
	return buf.Bytes()
}

func appendCode(buf *bytes.Buffer, in string, category int) {
	switch category {
	case None:
		buf.WriteString(html.EscapeString(in))

	case Function:
		writeSpan(buf, "fn", in)
	case Keyword:
		writeSpan(buf, "kw", in)
	case Type:
		writeSpan(buf, "ty", in)
	case Number:
		writeSpan(buf, "num", in)
	case Comment:
		writeSpan(buf, "com", in)
	case String:
		writeSpan(buf, "str", in)
	case Miscellaneous:
		writeSpan(buf, "op", in)
	}
}

func writeSpan(buf *bytes.Buffer, class string, value string) {
	fmt.Fprintf(buf, `<span class="%s">%s</span>`, class, html.EscapeString(value))
}

func peak(block string, i int) rune {
	next := i + 1
	if next >= len(block) {
		return ' '
	}
	return rune(block[next])
}

func isPrevious(block string, i int, target byte) bool {
	if i-1 < 0 {
		return false
	}
	return block[i-1] == target
}

func flush(buf *bytes.Buffer, chunk *strings.Builder, category *int, next int) {
	appendCode(buf, chunk.String(), *category)
	chunk.Reset()
	*category = next
}

func word(in string, sep rune) string {
	end := strings.Index(in, string(sep))
	if end == -1 {
		return ""
	}
	return in[:end]
}
