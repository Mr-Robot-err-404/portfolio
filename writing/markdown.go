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

				switch language {
				case Odin:
					buf.WriteString("<pre><code>")
					buf.Write(highlightOdin(code.String()))
					buf.WriteString("</code></pre>")
				default:
					buf.WriteString("<pre><code>")
					buf.Write(code.Bytes())
					buf.WriteString("</code></pre>")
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

			if strings.HasPrefix(line, "```odin") {
				language = Odin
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

	idx := strings.Index(line, "[^")
	if idx == -1 {
		buf.WriteString(line)
		return handleLinks(replaceTarget(buf.String(), func(idx int) bool {
			return buf.String()[idx] == byte(Backtick)
		}))
	}
	buf.WriteString(html.EscapeString(line[:idx]))
	rest := line[idx:]
	n, end := parseNote(rest)

	note, ok := footer[n]
	if !ok {
		fmt.Println("note wasn't found", n)
		buf.WriteString(line[end:])
		return handleLinks(replaceTarget(buf.String(), func(idx int) bool {
			return buf.String()[idx] == byte(Backtick)
		}))
	}
	fmt.Fprintf(&buf, `<sup><a href="#note-%d" id="ref-%d">%d</a></sup>`, n, n, n)
	fmt.Fprintf(&buf, `<span class="note" id="note-%d"><sup>%d</sup>%s</span>`, n, n, html.EscapeString(note))
	buf.WriteString(rest[end+1:])
	return handleLinks(replaceTarget(buf.String(), func(idx int) bool {
		return buf.String()[idx] == byte(Backtick)
	}))
}

func handleLinks(in string) []byte {
	buf := bytes.Buffer{}
	idx := strings.Index(in, "[")

	if idx == -1 {
		buf.WriteString(in)
		return buf.Bytes()
	}
	buf.WriteString(in[:idx])
	end := strings.Index(in, "]")

	if end == -1 {
		buf.WriteString(in[idx+1:])
		return buf.Bytes()
	}
	display := in[idx+1 : end]
	rest := in[end+1:]

	if !strings.Contains(rest, "(") || !strings.Contains(rest, ")") {
		buf.WriteString(rest)
		return buf.Bytes()
	}
	open := strings.Index(rest, "(")
	closer := strings.Index(rest, ")")
	link := rest[open+1 : closer]

	fmt.Fprintf(&buf, `<a href="%s">%s</a>`, html.EscapeString(link), html.EscapeString(display))
	buf.WriteString(rest[closer+1:])
	return buf.Bytes()
}

func replaceTarget(in string, target func(idx int) bool) string {
	buf := bytes.Buffer{}
	prev := strings.Builder{}

	for i := 0; i < len(in); i++ {
		if !target(i) {
			prev.WriteByte(in[i])
			continue
		}
		buf.WriteString(prev.String())
		prev.Reset()

		rest := in[i+1:]
		idx := strings.Index(rest, string(Backtick))
		if idx == -1 {
			prev.WriteString(rest)
			break
		}
		block := rest[:idx]
		buf.WriteString("<code>")
		buf.WriteString(block)
		buf.WriteString("</code>")
		i += len(block) + 1
	}
	buf.WriteString(prev.String())
	return buf.String()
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
