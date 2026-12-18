package writing

import (
	"bytes"
	"fmt"
	"html"
	"slices"
	"strings"
	"time"

	"github.com/Mr-Robot-err-404/portfolio/content"
)

type Article struct {
	slug     string
	date     time.Time
	title    string
	subtitle string
}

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

func parse(body string, article Article) []byte {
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

func ParseArticles() ([]Article, map[string][]byte) {
	entries, err := content.FS.ReadDir("writing")
	if err != nil {
		panic(err)
	}
	var articles []Article
	pages := make(map[string][]byte)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name, _ := strings.CutSuffix(entry.Name(), ".md")

		if len(name) == 0 {
			continue
		}
		data, err := content.FS.ReadFile(fmt.Sprintf("writing/%s", entry.Name()))

		if err != nil {
			panic(err)
		}
		parts := strings.SplitN(string(data), "---\n", 3)
		meta := strings.TrimSpace(parts[1])
		body := strings.TrimSpace(parts[2])

		if len(meta) == 0 || len(body) == 0 {
			panic("no metadata found")
		}
		article := Article{slug: name}

		for str := range strings.SplitSeq(meta, "\n") {
			trim := strings.TrimSpace(str)

			if len(str) == 0 {
				continue
			}
			if title, ok := strings.CutPrefix(trim, "title:"); ok {
				article.title = strings.TrimSpace(title)
				continue
			}
			if subtitle, ok := strings.CutPrefix(trim, "subtitle:"); ok {
				article.subtitle = strings.TrimSpace(subtitle)
				continue
			}
			if ts, ok := strings.CutPrefix(trim, "date:"); ok {
				date, err := time.Parse(time.DateOnly, strings.TrimSpace(ts))
				if err != nil {
					panic(err)
				}
				article.date = date
				continue
			}
		}
		if len(article.title) == 0 || article.date.IsZero() {
			panic("article metadata incomplete")
		}
		articles = append(articles, article)
		pages[article.slug] = parse(body, article)
	}
	slices.SortFunc(articles, func(a, b Article) int { return b.date.Compare(a.date) })
	return articles, pages
}

func ArticleList(articles []Article) []byte {
	var buf bytes.Buffer

	buf.Write(readContent("template/start.html"))
	buf.Write(readContent("template/header.html"))
	buf.Write(readContent("template/list_header.html"))

	for _, item := range articles {
		writeListItem(&buf, item)
	}
	writeClosingTags(&buf)
	return buf.Bytes()
}

func writeListItem(buf *bytes.Buffer, article Article) {
	writeLine(buf, "<li>")
	writeLine(buf, fmt.Sprintf(`<a href="/writing/%s">`, article.slug))
	writeLine(buf, fmt.Sprintf(`<time datetime="%s">%s</time>`, article.date.Format("2006-01-02"), article.date.Format("Jan 02")))
	writeLine(buf, fmt.Sprintf(`<span class="title">%s</span>`, html.EscapeString(article.title)))
	writeLine(buf, fmt.Sprintf(`<span class="sub">%s</span>`, html.EscapeString(article.subtitle)))
	writeLine(buf, "</a>")
	writeLine(buf, "</li>")
}

func writeLine(buf *bytes.Buffer, str string) {
	buf.WriteString(str)
	buf.WriteByte('\n')
}

func writeClosingTags(buf *bytes.Buffer) {
	writeLine(buf, "</ol>")
	writeLine(buf, "</main>")
	writeLine(buf, "</body>")
	writeLine(buf, "</html>")
}

func readContent(name string) []byte {
	data, err := content.FS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
