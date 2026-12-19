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
	HashTag    rune = '#'
	Backtick   rune = '`'
	RightArrow rune = '>'
	Hat        rune = '^'
)

func debugBlock(block int) {
	switch block {
	case NoBlock:
		fmt.Println("BLOCK :: NONE")
	case ParagraphBlock:
		fmt.Println("BLOCK :: PARAGRAPH")
	case CodeBlock:
		fmt.Println("BLOCK :: CODE")
	}
}

func markdownToHTML(body string, article Article) []byte {
	body, footer := parseFooter(body)

	var buf bytes.Buffer
	buf.Grow(len(body) * 2)

	buf.Write(readContent("template/article_start.html"))
	writeLine(&buf, fmt.Sprintf(`<title>%s :: Doctor_Schultz</title>`, html.EscapeString(article.title)))
	writeLine(&buf, "</head>")
	writeLine(&buf, "<body>")
	buf.Write(readContent("template/header.html"))

	writeLine(&buf, `<main class="layout">`)
	writeLine(&buf, `<article>`)
	writeLine(&buf, fmt.Sprintf(`<h1>%s</h1>`, html.EscapeString(article.title)))
	writeLine(&buf, `<div class="byline">`)

	date := article.date.Format(time.DateOnly)
	writeLine(&buf, fmt.Sprintf(`<time class="date" datetime="%s">%s</time>`, date, date))
	writeLine(&buf, fmt.Sprintf(`<p class="standfirst">%s</p>`, html.EscapeString(article.subtitle)))
	writeLine(&buf, "</div>")

	block := NoBlock

	for line := range strings.SplitSeq(body, "\n") {
		line = strings.TrimSpace(line)

		if len(line) == 0 {
			switch block {
			case ParagraphBlock:
				writeLine(&buf, "</p>")
				block = NoBlock

			case CodeBlock:
			}
			continue
		}
		switch block {
		case ParagraphBlock:
			paragraph(&buf, line, footer)
			continue

		case CodeBlock:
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

		case Backtick:
			if block == CodeBlock {
				block = NoBlock
				continue
			}
			block = CodeBlock
		default:
			block = ParagraphBlock
			buf.WriteString("<p>")
			paragraph(&buf, line, footer)
		}
	}
	buf.Write(readContent("template/close_article.html"))
	return buf.Bytes()
}

func paragraph(buf *bytes.Buffer, line string, footer map[uint16]string) {
	idx := strings.Index(line, "[^")
	if idx == -1 {
		buf.WriteString(line)
		return
	}
	buf.WriteString(line[:idx])
	rest := line[idx:]
	n, end := parseNote(rest)

	note, ok := footer[n]
	if !ok {
		fmt.Println("note wasn't found", n)
		buf.WriteString(line[end:])
		return
	}
	fmt.Fprintf(buf, `<sup><a href="#note-%d" id="ref-%d">%d</a></sup>`, n, n, n)
	fmt.Fprintf(buf, `<span class="note" id="note-%d"><sup>%d</sup>%s</span>`, n, n, html.EscapeString(note))
	buf.WriteString(rest[end+1:])
}

func parseFooter(body string) (string, map[uint16]string) {
	footer := make(map[uint16]string)
	suffix := strings.Builder{}
	split := strings.Split(body, "\n")

	for _, curr := range slices.Backward(split) {
		line := strings.TrimSpace(curr)
		if len(line) == 0 {
			continue
		}
		if line[0] != '[' {
			break
		}
		suffix.WriteString(curr)
		suffix.WriteRune('\n')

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
