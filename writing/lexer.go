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
	Identifier int = iota + 1
	Operator
	Comment
	String
	SingleQuote
	EscapeString
	Number
	Space
	Newline
)

type Token struct {
	enum  int
	chunk string
	start int
	end   int
}

var (
	Operators   = []rune{'+', '-', '*', '/', '%', '&', '|', '^', '~', '!', '=', '<', '>'}
	Punctuation = []rune{':', ';', '{', '}', '[', ']', '(', ')', ',', '.'}
	Other       = []rune{'?', '#', '$', '@'}
)

var AllOperators = append(Operators, append(Punctuation, Other...)...)

var MultiOps = []string{
	"<<=", ">>=", "&&=", "||=", "..<", "..=", "---",
	"::", ":=", "==", "!=", "<=", ">=", "&&", "||", "<<", ">>",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "~=", "%%", "&~", "->",
}
var EndShellFlag = []rune{' ', '\t', '\n', '|', '&', ';', '(', ')', '<', '>'}

var GeneralKeywords = []string{"return", "if", "do", "for", "range", "switch", "case", "proc", "dynamic", "continue", "cast", "in", "var"}
var DataKeywords = []string{"struct", "enum", "union"}
var Keywords = append(GeneralKeywords, DataKeywords...)

var ModuleKeywords = []string{"package", "import", "export"}
var BuiltInKeywords = []string{"len", "nil", "context"}

func highlightOdin(block string) []byte {
	buf := bytes.Buffer{}
	tokens := parseOdinTokens(block)

	for i := 0; i < len(tokens); i++ {
		for j := i; j < len(tokens); j++ {
			if tokens[j].enum == Space || tokens[j].enum == Newline {
				buf.WriteString(tokens[j].chunk)
				continue
			}
			i = j
			break
		}
		current := tokens[i]

		switch current.enum {
		case Identifier:
			switch {
			case isAllCaps(current.chunk):
				writeSpan(&buf, "num", current.chunk)

			case slices.Contains(Keywords, current.chunk):
				writeSpan(&buf, "kw", current.chunk)

			case slices.Contains(ModuleKeywords, current.chunk):
				writeSpan(&buf, "module", current.chunk)

			case slices.Contains(BuiltInKeywords, current.chunk):
				writeSpan(&buf, "op", current.chunk)

			case isFunction(tokens, i):
				writeSpan(&buf, "fn", current.chunk)

			case isType(tokens, i):
				writeSpan(&buf, "ty", current.chunk)

			case isField(tokens, i):
				writeSpan(&buf, "field", current.chunk)

			default:
				buf.WriteString(current.chunk)
			}

		case Number:
			writeSpan(&buf, "num", current.chunk)

		case Operator:
			writeSpan(&buf, "op", current.chunk)

		case Comment:
			writeSpan(&buf, "com", current.chunk)

		case String, EscapeString, SingleQuote:
			symbol := Symbol{tokens: tokens, idx: i}
			symbol.previous()

			if symbol.chunk == "proc" {
				writeSpan(&buf, "module", current.chunk)
				continue
			}
			writeSpan(&buf, "str", current.chunk)

		default:
			buf.WriteString(current.chunk)
		}
	}
	return buf.Bytes()
}

func parseOdinTokens(block string) []Token {
	tokens := []Token{}
	chunk := strings.Builder{}

	for i := 0; i < len(block); {
		r := rune(block[i])
		token := Token{start: i, end: i + 1}
		switch {
		case r == '/' && block[i+1] == '/':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current == '\n'
			})
			token = Token{enum: Comment, chunk: chunk.String(), start: i, end: end}

		case r == '/' && block[i+1] == '*':
			chunk.WriteByte(block[i])
			end := len(block)

			for j := i + 1; j < len(block); j++ {
				if block[j] == '*' && block[j+1] == '/' {
					end = j
					break
				}
				chunk.WriteByte(block[j])
			}
			token = Token{enum: Comment, chunk: chunk.String(), start: i, end: end}

		case slices.Contains(AllOperators, r):
			end := scan(&chunk, block, i, func(current rune) bool {
				if len(chunk.String()) == 0 {
					return !slices.Contains(AllOperators, current)
				}
				return !slices.Contains(MultiOps, chunk.String()+string(current))
			})
			token = Token{enum: Operator, chunk: chunk.String(), start: i, end: end}

		case unicode.IsLetter(r):
			end := scan(&chunk, block, i, func(current rune) bool {
				return !unicode.IsLetter(current) && !unicode.IsNumber(current) && current != '_'
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}

		case unicode.IsNumber(r):
			end := scan(&chunk, block, i, func(current rune) bool {
				hexLetters := []rune{'a', 'b', 'c', 'd', 'e', 'f', 'x'}
				return !unicode.IsNumber(current) && !slices.Contains(hexLetters, current) && current != '_' && current != '.'
			})
			token = Token{enum: Number, chunk: chunk.String(), start: i, end: end}

		case r == ' ', r == '\t':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current != ' ' && current != '\t'
			})
			token = Token{enum: Space, chunk: chunk.String(), start: i, end: end}

		case r == '\n':
			token = Token{enum: Newline, chunk: string(r), start: i, end: i + 1}

		case r == '"':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '"' })
			chunk.WriteRune('"')
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}

		case r == '\'':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '\'' })
			chunk.WriteRune('\'')
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}

		case r == '`':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '`' })
			chunk.WriteRune('`')
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}
		}
		chunk.Reset()
		tokens = append(tokens, token)
		i += (token.end - token.start)
	}
	return tokens
}

func parseMarkdownTokens(block string) []Token {
	tokens := []Token{}
	chunk := strings.Builder{}

	for i := 0; i < len(block); {
		r := rune(block[i])
		token := Token{start: i, end: i + 1}
		switch {
		case unicode.IsLetter(r):
			end := scan(&chunk, block, i, func(current rune) bool {
				return !unicode.IsLetter(current) && !unicode.IsNumber(current) && current != '_'
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}

		case unicode.IsNumber(r):
			end := scan(&chunk, block, i, func(current rune) bool {
				hexLetters := []rune{'a', 'b', 'c', 'd', 'e', 'f', 'x'}
				return !unicode.IsNumber(current) && !slices.Contains(hexLetters, current) && current != '_' && current != '.'
			})
			token = Token{enum: Number, chunk: chunk.String(), start: i, end: end}

		case slices.Contains(AllOperators, r):
			end := scan(&chunk, block, i, func(current rune) bool {
				if len(chunk.String()) == 0 {
					return !slices.Contains(AllOperators, current)
				}
				return !slices.Contains(MultiOps, chunk.String()+string(current))
			})
			token = Token{enum: Operator, chunk: chunk.String(), start: i, end: end}

		case r == ' ', r == '\t':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current != ' ' && current != '\t'
			})
			token = Token{enum: Space, chunk: chunk.String(), start: i, end: end}

		case r == '\n':
			token = Token{enum: Newline, chunk: string(r), start: i, end: i + 1}

		case r == '"':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '"' })
			chunk.WriteRune('"')
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}

		case r == '\'':
			chunk.WriteRune('\'')
			token = Token{enum: SingleQuote, chunk: chunk.String(), start: i, end: i + 1}

		case r == '`':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '`' })
			chunk.WriteRune('`')
			token = Token{enum: EscapeString, chunk: chunk.String(), start: i, end: end + 1}
		}
		chunk.Reset()
		tokens = append(tokens, token)
		i += (token.end - token.start)
	}
	return tokens
}

func parseShellTokens(block string) []Token {
	tokens := []Token{}
	chunk := strings.Builder{}

	for i := 0; i < len(block); {
		r := rune(block[i])
		token := Token{start: i, end: i + 1}
		switch {
		case r == '#':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current == '\n'
			})
			token = Token{enum: Comment, chunk: chunk.String(), start: i, end: end}

		case r == '-':
			end := scan(&chunk, block, i, func(current rune) bool {
				return slices.Contains(EndShellFlag, current)
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}

		case r == ' ', r == '\t':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current != ' ' && current != '\t'
			})
			token = Token{enum: Space, chunk: chunk.String(), start: i, end: end}

		case r == '\n':
			token = Token{enum: Newline, chunk: string(r), start: i, end: i + 1}

		default:
			end := scan(&chunk, block, i, func(current rune) bool {
				return slices.Contains(EndShellFlag, current)
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}

		}
		chunk.Reset()
		tokens = append(tokens, token)
		i += (token.end - token.start)
	}
	return tokens
}

type Compare func(current rune) bool

func scan(chunk *strings.Builder, block string, start int, compare Compare) int {
	chunk.WriteByte(block[start])

	for i := start + 1; i < len(block); i++ {
		if compare(rune(block[i])) {
			return i
		}
		chunk.WriteByte(block[i])
	}
	return len(block)
}

func isField(tokens []Token, i int) bool {
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.previous()

	if symbol.chunk == "." {
		symbol.previous()
		return symbol.enum == Identifier
	}
	symbol.idx = i
	symbol.next()

	if symbol.chunk != ":" && symbol.chunk != "=" {
		return false
	}
	symbol.idx = i
	return nestedInStruct(&symbol)
}

func isFunction(tokens []Token, i int) bool {
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.next()

	if symbol.enum != Operator {
		return false
	}
	if symbol.chunk == "(" {
		return true
	}
	if symbol.chunk == "::" {
		symbol.next()
		return symbol.chunk == "proc"
	}
	return false
}

func isType(tokens []Token, i int) bool {
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.previous()

	if symbol.chunk == "^" || symbol.chunk == "->" {
		return true
	}
	if symbol.chunk == ":" {
		return nestedInStruct(&symbol)
	}
	if symbol.chunk == "]" && !occursBetween(tokens, symbol.idx, i+1, "\n") {
		return true
	}
	symbol.idx = i
	symbol.next()

	if symbol.chunk == "{" {
		symbol.idx = i
		symbol.previous()

		if symbol.chunk == "switch" {
			return false
		}
		if symbol.enum == Identifier {
			return true
		}
		if symbol.enum == Operator {
			if symbol.chunk == ":=" {
				return true
			}
			return false
		}
		return false
	}
	if symbol.chunk == "::" {
		symbol.next()

		if symbol.enum != Identifier {
			return false
		}
		return slices.Contains(DataKeywords, symbol.chunk)
	}
	return false
}

type Symbol struct {
	Token
	idx    int
	tokens []Token
}

func (symbol *Symbol) previous() {
	for i := symbol.idx - 1; i >= 0; i-- {
		token := symbol.tokens[i]
		if token.enum == Space || token.enum == Newline {
			continue
		}
		symbol.idx = i
		symbol.Token = token
		return
	}
}

func (symbol *Symbol) next() {
	for i := symbol.idx + 1; i < len(symbol.tokens); i++ {
		token := symbol.tokens[i]
		if token.enum == Space || token.enum == Newline {
			continue
		}
		symbol.idx = i
		symbol.Token = token
		return
	}
	symbol.Token = Token{}
}

func nestedInStruct(symbol *Symbol) bool {
	for {
		symbol.previous()
		if symbol.chunk == "" {
			return false
		}
		if symbol.chunk == "," {
			return true
		}
		if symbol.chunk == "[" {
			return false
		}
		if symbol.chunk == "(" {
			symbol.previous()
			return symbol.chunk == "proc" || symbol.chunk == `"c"`
		}
		if symbol.chunk == "{" {
			symbol.previous()
			return symbol.enum == Identifier
		}
	}
}

func occursBetween(tokens []Token, start int, end int, target string) bool {
	for i := start; i < end; i++ {
		if tokens[i].chunk == target {
			return true
		}
	}
	return false
}

func writeCode(buf *bytes.Buffer, class string, value string) {
	fmt.Fprintf(buf, `<code class="%s">%s</code>`, class, html.EscapeString(value))
}

func writeSpan(buf *bytes.Buffer, class string, value string) {
	fmt.Fprintf(buf, `<span class="%s">%s</span>`, class, html.EscapeString(value))
}

func isAllCaps(identifier string) bool {
	for _, r := range identifier {
		if unicode.IsLetter(r) && !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}
