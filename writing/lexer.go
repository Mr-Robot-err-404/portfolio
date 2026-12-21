package writing

import (
	"bytes"
	"slices"
	"strings"
	"unicode"
)

const (
	Identifier int = iota + 1
	Operator
	Comment
	String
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

func HighlightOdin(block string) []byte {
	buf := bytes.Buffer{}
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
				return !slices.Contains(AllOperators, current)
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
			token = Token{enum: Space, chunk: string(r), start: i, end: end}

		case r == '\n':
			token = Token{enum: Newline, chunk: string(r), start: i, end: i + 1}

		case r == '"':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '"' })
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}

		case r == '\'':
			end := scan(&chunk, block, i, func(current rune) bool { return current == '\'' })
			token = Token{enum: String, chunk: chunk.String(), start: i, end: end + 1}
		}
		chunk.Reset()
		tokens = append(tokens, token)
		i += (token.end - token.start)
	}
	return buf.Bytes()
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
