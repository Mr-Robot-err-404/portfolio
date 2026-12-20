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
)

var Keywords = []string{"return", "if", "do", "struct"}

func highlightOdin(block string) []byte {
	buf := bytes.Buffer{}
	chunk := strings.Builder{}
	category := None

	for i, r := range block {
		switch {
		case unicode.IsUpper(r):
			if category == None {
				flush(&buf, &chunk, &category, Type)
			}

		case unicode.IsNumber(r):
			if category == None {
				flush(&buf, &chunk, &category, Number)
			}

		case unicode.IsLetter(r):
			if category != None {
				chunk.WriteRune(r)
				continue
			}
			switch {
			case slices.Contains(Keywords, word(block[i:], ' ')) && (isPrevious(block, i, ' ') || isPrevious(block, i, '\n')):
				flush(&buf, &chunk, &category, Keyword)

			case slices.Contains(Keywords, word(block[i:], '\n')) && (isPrevious(block, i, ' ') || isPrevious(block, i, '\n')):
				flush(&buf, &chunk, &category, Keyword)

			case word(block[i:], '(') == "proc" && isPrevious(block, i, ' '):
				flush(&buf, &chunk, &category, Keyword)

			case word(block[i:], ']') == "dynamic" && isPrevious(block, i, '['):
				flush(&buf, &chunk, &category, Keyword)

			default:
				str := word(block[i:], '(')
				switch {
				case len(str) == 0 || strings.Contains(str, "\n"):
				case !strings.Contains(str, " ") || strings.HasSuffix(str, " :: proc"):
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

		case r == '/':
			if block[i:i+2] == "//" {
				flush(&buf, &chunk, &category, Comment)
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
	}
}

func writeSpan(buf *bytes.Buffer, class string, value string) {
	fmt.Fprintf(buf, `<span class="%s">%s</span>`, class, html.EscapeString(value))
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
