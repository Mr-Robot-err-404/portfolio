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

type Article struct {
	slug     string
	date     time.Time
	title    string
	subtitle string
	series   string
	episode  int
}

func ParseArticles() ([]Article, map[string][]byte) {
	entries, err := FS.ReadDir("posts")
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
		data, err := FS.ReadFile(fmt.Sprintf("posts/%s", entry.Name()))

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
			if series, ok := strings.CutPrefix(trim, "series:"); ok {
				article.series = strings.TrimSpace(series)
				continue
			}
			if episode, ok := strings.CutPrefix(trim, "episode:"); ok {
				n, err := strconv.ParseInt(strings.TrimSpace(episode), 10, 32)
				if err != nil {
					panic(err)
				}
				article.episode = int(n)
				continue
			}
		}
		if len(article.title) == 0 || article.date.IsZero() {
			panic("article metadata incomplete")
		}
		articles = append(articles, article)
		pages[article.slug] = markdownToHTML(body, article)
	}
	slices.SortFunc(articles, func(a, b Article) int { return b.date.Compare(a.date) })
	return articles, pages
}

func ArticleList(articles []Article) []byte {
	var buf bytes.Buffer

	buf.Write(readContent("templates/start.html"))
	buf.Write(readContent("templates/header.html"))
	buf.Write(readContent("templates/list_header.html"))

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
	if len(article.series) > 0 {
		writeLine(buf, fmt.Sprintf(`<span class="series">[%s] #%d</span>`, html.EscapeString(article.series), article.episode))
	}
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
	data, err := FS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
