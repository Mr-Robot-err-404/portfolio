package writing

import (
	"bytes"
	"fmt"
	"html"
	"strings"
)

const (
	None int = iota
	Function
	Keyword
	Type
	Number
	Comment
)

func appendCode(buf *bytes.Buffer, in string, category int) {
	switch category {
	case None:
		buf.WriteString(html.EscapeString(in))

	case Function:
	case Keyword:
	case Type:
	case Number:
	case Comment:
		fmt.Fprintf(buf, `<span class="com">%s</span>`, html.EscapeString(in))
	}
}

func highlightOdin(block string) []byte {
	buf := bytes.Buffer{}
	chunk := strings.Builder{}
	category := None

	for i, r := range block {
		switch r {
		case '/':
			if strings.HasPrefix(block[i:], "//") {
				appendCode(&buf, chunk.String(), category)
				chunk.Reset()
				category = Comment
			}
		}
		chunk.WriteRune(r)
	}
	appendCode(&buf, chunk.String(), category)
	return buf.Bytes()
}
