package writing

import (
	"bytes"
	"fmt"
	"html"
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
)

func markdownToHTML(body string, article Article) []byte {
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
			buf.WriteString(line)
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
			writeLine(&buf, line)
		}
	}
	buf.Write(readContent("template/close_article.html"))
	return buf.Bytes()
}
