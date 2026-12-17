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

func Parse(markdown string) []byte {
	var buf bytes.Buffer

	return buf.Bytes()
}

func parseArticles() []Article {
	entries, err := content.FS.ReadDir("writing")
	if err != nil {
		panic(err)
	}
	var articles []Article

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
		lines := strings.Split(string(data), "---\n")

		if len(lines) < 2 || len(strings.TrimSpace(lines[1])) == 0 {
			panic("no metadata found")
		}
		article := Article{slug: name}

		for str := range strings.SplitSeq(lines[1], "\n") {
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
				date, err := time.Parse("2006-01-02", strings.TrimSpace(ts))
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
	}
	slices.SortFunc(articles, func(a, b Article) int { return b.date.Compare(a.date) })
	return articles
}

func ArticleList() []byte {
	var buf bytes.Buffer

	articles := parseArticles()
	buf.Write(readContent("template/start.html"))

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
