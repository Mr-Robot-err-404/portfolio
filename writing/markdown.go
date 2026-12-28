package writing

import (
	"bytes"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	NoBlock int = iota
	ParagraphBlock
	CodeBlock
)
const (
	Text int = iota
	Odin
	Assembly
	Shell
)

const (
	HashTag    rune = '#'
	Backtick   rune = '`'
	RightArrow rune = '>'
	Hat        rune = '^'
)

func markdownToHTML(body string, article Article) []byte {
	body, footer := parseFooter(body)

	var buf bytes.Buffer
	buf.Grow(len(body) * 2)

	buf.Write(readContent("templates/article_start.html"))
	writeLine(&buf, fmt.Sprintf(`<title>%s | Doctor_Schultz</title>`, html.EscapeString(article.title)))
	writeLine(&buf, "</head>")
	writeLine(&buf, "<body>")
	buf.Write(readContent("templates/header.html"))

	writeLine(&buf, `<main class="layout">`)
	writeLine(&buf, `<article>`)
	writeLine(&buf, fmt.Sprintf(`<h1>%s</h1>`, html.EscapeString(article.title)))

	writeLine(&buf, `<div class="byline">`)
	date := article.date.Format(time.DateOnly)
	writeLine(&buf, fmt.Sprintf(`<time class="date" datetime="%s">%s</time>`, date, date))
	writeLine(&buf, fmt.Sprintf(`<p class="standfirst">%s</p>`, html.EscapeString(article.subtitle)))
	writeLine(&buf, "</div>")

	if len(article.series) > 0 {
		series := strings.ToUpper(article.series[0:1]) + article.series[1:]
		writeLine(&buf, fmt.Sprintf(`<p class="series">%s, episode %d</p>`, html.EscapeString(series), article.episode))
	}
	code := bytes.Buffer{}
	block := NoBlock
	language := Text

	for raw := range strings.SplitSeq(body, "\n") {
		line := strings.TrimSpace(raw)

		if len(line) == 0 {
			switch block {
			case ParagraphBlock:
				writeLine(&buf, "</p>")
				block = NoBlock

			case CodeBlock:
				code.WriteRune('\n')
			}
			continue
		}
		if rune(line[0]) == Backtick {
			if block == CodeBlock {
				block = NoBlock
				payload := strings.TrimRight(code.String(), "\n")
				switch language {
				case Odin:
					writeCodeBlock(&buf, highlightOdin(payload))
				case Shell:
					writeCodeBlock(&buf, highlightShell(payload))
				case Assembly:
					writeCodeBlock(&buf, highlightAssembly(payload))
				default:
					writeCodeBlock(&buf, bytes.TrimRight(code.Bytes(), "\n"))
				}
				code.Reset()
				language = Text
				continue
			}
			if !strings.HasPrefix(line, "```") {
				block = ParagraphBlock
				buf.Write(paragraph(line, footer))
				continue
			}
			block = CodeBlock
			switch strings.TrimPrefix(line, "```") {
			case "odin":
				language = Odin
			case "shell":
				language = Shell
			case "asm":
				language = Assembly
			}
			continue
		}
		switch block {
		case ParagraphBlock:
			buf.Write(paragraph(line, footer))
			continue

		case CodeBlock:
			code.WriteString(raw)
			code.WriteRune('\n')
			continue
		}
		switch rune(line[0]) {
		case HashTag:
			title := strings.TrimLeft(line, string(HashTag))
			n := len(line) - len(title)
			title = strings.TrimSpace(title)

			fmt.Fprintf(&buf, "<h%d>", n)
			buf.WriteString(title)
			writeLine(&buf, fmt.Sprintf("</h%d>", n))

		case RightArrow:
			line = strings.TrimPrefix(line, string(RightArrow))
			buf.WriteString("<blockquote><p>")
			buf.WriteString(line)
			writeLine(&buf, "</p></blockquote>")

		default:
			block = ParagraphBlock
			buf.WriteString("<p>")
			buf.Write(paragraph(line, footer))
		}
	}
	buf.Write(readContent("templates/close_article.html"))
	return buf.Bytes()
}

func paragraph(line string, footer map[uint16]string) []byte {
	buf := bytes.Buffer{}
	bold := false
	tokens := parseMarkdownTokens(line)

	for i := 0; i < len(tokens); i++ {
		fastForwardEmptySpace(&buf, tokens, &i)
		current := tokens[i]

		switch current.enum {
		case Operator:
			switch {
			case isLink(tokens, i):
				display, target, end := parseLink(tokens, i)
				writeLink(&buf, target, display, "kw")
				i = end

			case isAppendix(tokens, i):
				key, end := parseAppendix(tokens, i)
				note := footer[key]
				writeAppendix(&buf, key, string(paragraph(note, footer)))
				i = end

			case isBold(tokens, i):
				if bold {
					buf.WriteString("</strong>")
				} else {
					buf.WriteString("<strong>")
				}
				bold = !bold
				i++

			default:
				buf.WriteString(current.chunk)
			}

		case EscapeString:
			writeCode(&buf, "ty", strings.Trim(current.chunk, string(Backtick)))

		case String:
			writeSpan(&buf, "str", current.chunk)

		default:
			buf.WriteString(current.chunk)
		}
	}
	return buf.Bytes()
}

func parseAppendix(tokens []Token, idx int) (uint16, int) {
	start := idx + 2
	end := start
	b := strings.Builder{}

	for i := start; i < len(tokens); i++ {
		if tokens[i].chunk == "]" {
			end = i
			break
		}
		b.WriteString(tokens[i].chunk)
	}
	n, err := strconv.ParseUint(b.String(), 10, 32)
	if err != nil {
		panic(err)
	}
	return uint16(n), end
}

func isAppendix(tokens []Token, i int) bool {
	if tokens[i].chunk != "[" {
		return false
	}
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.next()
	return symbol.chunk == "^"
}

func isLink(tokens []Token, i int) bool {
	if tokens[i].chunk != "[" {
		return false
	}
	symbol := Symbol{idx: i, tokens: tokens}
	symbol.next()

	for {
		if symbol.chunk == "]" {
			break
		}
		if symbol.chunk == "" {
			return false
		}
		symbol.next()
	}
	symbol.next()

	if symbol.chunk != "(" {
		return false
	}
	for {
		if symbol.chunk == ")" {
			return true
		}
		if symbol.chunk == "" {
			return false
		}
		symbol.next()
	}
}

func parseLink(tokens []Token, idx int) (string, string, int) {
	display := strings.Builder{}
	target := strings.Builder{}
	end := idx

	for i := idx + 1; i < len(tokens); i++ {
		if tokens[i].chunk == "]" {
			end = i + 2
			break
		}
		display.WriteString(tokens[i].chunk)
	}
	for i := end; i < len(tokens); i++ {
		if tokens[i].chunk == ")" {
			end = i
			break
		}
		target.WriteString(tokens[i].chunk)
	}
	return display.String(), target.String(), end
}

func prepend(suffix *strings.Builder, current string) {
	str := suffix.String()
	suffix.Reset()
	suffix.WriteString(current)

	if len(str) > 0 {
		suffix.WriteRune('\n')
		suffix.WriteString(str)
	}
}

func parseFooter(body string) (string, map[uint16]string) {
	footer := make(map[uint16]string)
	suffix := strings.Builder{}
	split := strings.Split(body, "\n")

	for _, curr := range slices.Backward(split) {
		line := strings.TrimSpace(curr)
		if len(line) == 0 {
			prepend(&suffix, curr)
			continue
		}
		if line[0] != '[' {
			break
		}
		prepend(&suffix, curr)

		n, idx := parseNote(line)
		footer[n] = strings.TrimSpace(line[idx+2:])
	}
	return strings.TrimSuffix(body, suffix.String()), footer
}

func parseNote(in string) (uint16, int) {
	if len(in) < 4 || in[1] != byte(Hat) || !strings.ContainsRune(in, ']') {
		panic("invalid appendix entry")
	}
	idx := strings.IndexRune(in, ']')
	n, err := strconv.ParseUint(in[2:idx], 10, 32)

	if err != nil {
		panic(err)
	}
	return uint16(n), idx
}

func writeAppendix(buf *bytes.Buffer, n uint16, note string) {
	fmt.Fprintf(buf, `<sup class="ref">%d</sup>`, n)
	fmt.Fprintf(buf, `<span class="note" id="note-%d"><sup>%d</sup>%s</span>`, n, n, note)
}

func writeLink(buf *bytes.Buffer, target string, display string, class string) {
	fmt.Fprintf(buf, `<a href="%s" class="%s">%s</a>`, html.EscapeString(target), html.EscapeString(class), html.EscapeString(display))
}

func writeCodeBlock(buf *bytes.Buffer, code []byte) {
	buf.WriteString("<pre><code>")
	buf.Write(code)
	buf.WriteString("</code></pre>")
}

func isBold(tokens []Token, i int) bool {
	if i >= len(tokens)-1 {
		return false
	}
	return tokens[i].chunk == "*" && tokens[i+1].chunk == "*"
}
