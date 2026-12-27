package writing

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

var EndAsmIdentifier = []rune{',', '(', ')', '#', ' '}
var AssemblyKeywords = []string{".section", ".global", ".word"}
var RegisterName = []string{
	"zero",
	"ra",
	"sp",
	"gp",
	"tp",
	"t0",
	"t1",
	"t2",
	"s0",
	"s1",
	"a0",
	"a1",
	"a2",
	"a3",
	"a4",
	"a5",
	"a6",
	"a7",
	"s2",
	"s3",
	"s4",
	"s5",
	"s6",
	"s7",
	"s8",
	"s9",
	"s10",
	"s11",
	"t3",
	"t4",
	"t5",
	"t6",
}

func highlightAssembly(block string) []byte {
	buf := bytes.Buffer{}
	tokens := parseAssemblyTokens(block)

	for i := 0; i < len(tokens); i++ {
		fastForwardEmptySpace(&buf, tokens, &i)
		current := tokens[i]

		if current.chunk == "j" {
			fmt.Println(tokens[i-4], enumLabel(tokens[i-4].enum))
			fmt.Println(tokens[i-3], enumLabel(tokens[i-3].enum))
			fmt.Println(tokens[i-2], enumLabel(tokens[i-2].enum))
			fmt.Println(tokens[i-1], enumLabel(tokens[i-1].enum))
			fmt.Println(tokens[i], enumLabel(tokens[i].enum))
		}
		switch current.enum {
		case Comment:
			writeSpan(&buf, "com", current.chunk)

		case Operator:
			writeSpan(&buf, "op", current.chunk)

		case Identifier:
			switch {
			case strings.Contains(current.chunk, ":"):
				writeSpan(&buf, "fn", current.chunk)

			case slices.Contains(AssemblyKeywords, current.chunk):
				writeSpan(&buf, "kw", current.chunk)

			case isAssCommand(tokens, i):
				writeSpan(&buf, "cmd", current.chunk)

			case isAssModule(tokens, i):
				writeSpan(&buf, "module", current.chunk)

			case slices.Contains(RegisterName, current.chunk):
				writeSpan(&buf, "field", current.chunk)

			default:
				writeSpan(&buf, "ty", current.chunk)
			}
		default:
			buf.WriteString(current.chunk)
		}
	}
	return buf.Bytes()
}

func isAssModule(tokens []Token, idx int) bool {
	symbol := Symbol{tokens: tokens, idx: idx}
	symbol.previous()
	return symbol.chunk == ".section"
}

func isAssCommand(tokens []Token, idx int) bool {
	for i := idx - 1; i >= 0; i-- {
		if tokens[i].enum == Newline {
			return true
		}
		if tokens[i].enum != Space {
			return false
		}
	}
	return false
}

func parseAssemblyTokens(block string) []Token {
	tokens := []Token{}
	chunk := strings.Builder{}

	for i := 0; i < len(block); {
		r := rune(block[i])
		token := Token{start: i, end: i + 1}

		switch r {
		case '#':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current == '\n'
			})
			token = Token{enum: Comment, chunk: chunk.String(), start: i, end: end}

		case ' ', '\t':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current != ' ' && current != '\t'
			})
			token = Token{enum: Space, chunk: chunk.String(), start: i, end: end}

		case '\n':
			token = Token{enum: Newline, chunk: string(r), start: i, end: i + 1}

		case ',':
			chunk.WriteRune(r)
			token = Token{enum: Operator, chunk: string(r), start: i, end: i + 1}

		default:
			end := scan(&chunk, block, i, func(current rune) bool {
				return slices.Contains(EndAsmIdentifier, current) || current == rune(Newline)
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}
		}
		chunk.Reset()
		tokens = append(tokens, token)
		i += (token.end - token.start)
	}
	return tokens
}

func enumLabel(enum int) string {
	switch enum {
	case Identifier:
		return "Identifier"
	case Operator:
		return "Operator"
	case Comment:
		return "Comment"
	case String:
		return "String"
	case SingleQuote:
		return "SingleQuote"
	case EscapeString:
		return "EscapeString"
	case Number:
		return "Number"
	case Space:
		return "Space"
	case Newline:
		return "Newline"
	}
	return "unknown"
}
