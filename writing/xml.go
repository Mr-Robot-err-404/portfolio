package writing

import (
	"bytes"
	"fmt"
	"html"
	"time"
)

func BuildRSSFeed(articles []Article) []byte {
	buf := bytes.Buffer{}
	buf.Write(readContent("templates/rss.html"))

	for _, item := range articles {
		link := html.EscapeString(fmt.Sprintf(`https://doctorschultz.dev/writing/%s`, item.slug))
		writeLine(&buf, "<item>")
		writeLine(&buf, fmt.Sprintf(`<title>%s</title>`, html.EscapeString(item.title)))
		writeLine(&buf, fmt.Sprintf(`<link>%s</link>`, link))
		writeLine(&buf, fmt.Sprintf(`<guid>%s</guid>`, link))
		writeLine(&buf, fmt.Sprintf(`<pubDate>%s</pubDate>`, item.date.Format(time.RFC1123Z)))
		writeLine(&buf, fmt.Sprintf(`<description>%s</description>`, html.EscapeString(item.subtitle)))
		writeLine(&buf, "</item>")
	}
	buf.Write(readContent("templates/rss_close.html"))
	return buf.Bytes()
}
