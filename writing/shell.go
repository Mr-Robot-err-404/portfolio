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
				if previousToken(tokens, i).enum == Newline {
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
			if inCommand(tokens, i) {
				writeSpan(&buf, "cmd", current.chunk)
				continue
			}
			buf.WriteString(current.chunk)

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
	if tokens[idx].enum == Identifier && tokens[idx].chunk[0] != '-' {
		return true
	}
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
	return tokens[idx].enum == Identifier && previousToken(tokens, idx).enum == Newline && !isVariable(tokens, idx)
}

func isVariable(tokens []Token, i int) bool {
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.next()
	if symbol.chunk == "=" {
		return true
	}
	symbol.idx = i
	symbol.previous()

	if symbol.chunk == "{" {
		return true
	}
	return false
}
