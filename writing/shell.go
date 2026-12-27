package writing

import (
	"bytes"
	"slices"
	"strings"
)

func parseShellTokens(block string) []Token {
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

		case '-':
			end := scan(&chunk, block, i, func(current rune) bool {
				return slices.Contains(EndShellFlag, current)
			})
			token = Token{enum: Identifier, chunk: chunk.String(), start: i, end: end}

		case '(', ')', '"', '$', '{', '}', '@', '[', ']':
			chunk.WriteRune(r)
			token = Token{enum: Operator, chunk: chunk.String(), start: i, end: i + 1}

		case ' ', '\t':
			end := scan(&chunk, block, i, func(current rune) bool {
				return current != ' ' && current != '\t'
			})
			token = Token{enum: Space, chunk: chunk.String(), start: i, end: end}

		case '\n':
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

func highlightShell(block string) []byte {
	buf := bytes.Buffer{}
	tokens := parseShellTokens(block)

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
			case isVariable(tokens, i):
				buf.WriteString(current.chunk)

			default:
				previous := previousToken(tokens, i)

				if previous.enum == Newline || previous.chunk == "" {
					writeSpan(&buf, "fn", current.chunk)
					continue
				}
				if inCommand(tokens, i) {
					writeSpan(&buf, "cmd", current.chunk)
					continue
				}
				buf.WriteString(current.chunk)
			}

		case Operator:
			switch current.chunk {
			case "[", "@", "]":
				writeSpan(&buf, "op", current.chunk)
			case `"`:
				writeSpan(&buf, "str", current.chunk)
			default:
				buf.WriteString(current.chunk)
			}

		case Comment:
			writeSpan(&buf, "com", current.chunk)

		default:
			buf.WriteString(current.chunk)
		}
	}
	return buf.Bytes()
}

func previousToken(tokens []Token, i int) Token {
	if i == 0 {
		return Token{}
	}
	return tokens[i-1]
}

func inCommand(tokens []Token, idx int) bool {
	for {
		if idx < 0 || tokens[idx].enum == Newline {
			idx++
			for tokens[idx].enum != Identifier && tokens[idx].enum != Newline {
				idx++
			}
			break
		}
		idx--
	}
	if isVariable(tokens, idx) {
		return false
	}
	previous := previousToken(tokens, idx)
	return tokens[idx].enum == Identifier && (previous.enum == Newline || previous.chunk == "")
}

func isVariable(tokens []Token, i int) bool {
	if strings.HasSuffix(tokens[i].chunk, "=") {
		return true
	}
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.previous()

	if symbol.chunk == "{" {
		return true
	}
	return false
}
