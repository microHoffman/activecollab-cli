package activecollab

import (
	"encoding/json"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ActiveCollab 7.4.765 can truncate body_plain_text after the first
// paragraph, for example when the body contains an empty <p>&nbsp;</p>.
// The CLI therefore derives the plain text from the HTML body itself.

var (
	trailingLineSpace = regexp.MustCompile(`[ \t]+\n`)
	leadingLineSpace  = regexp.MustCompile(`\n[ \t]+`)
	repeatedSpace     = regexp.MustCompile(`[ \t]{2,}`)
	extraBlankLines   = regexp.MustCompile(`\n{3,}`)
)

var blockElements = map[atom.Atom]bool{
	atom.Address: true, atom.Article: true, atom.Aside: true, atom.Blockquote: true,
	atom.Dd: true, atom.Div: true, atom.Dl: true, atom.Dt: true, atom.Figcaption: true,
	atom.Figure: true, atom.Footer: true, atom.H1: true, atom.H2: true, atom.H3: true,
	atom.H4: true, atom.H5: true, atom.H6: true, atom.Header: true, atom.Hr: true,
	atom.Li: true, atom.Ol: true, atom.P: true, atom.Pre: true, atom.Section: true,
	atom.Table: true, atom.Tr: true, atom.Ul: true,
}

// PlainTextFromHTML converts an ActiveCollab HTML body to readable plain
// text. Block elements become line breaks, list items get a "- " prefix, and
// link targets that differ from the link text are kept in brackets.
func PlainTextFromHTML(body string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}

	var out strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(body))
	var links []string
	var linkText []string
	skipDepth := 0

	for {
		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken {
			break
		}
		token := tokenizer.Token()

		switch tokenType {
		case html.StartTagToken, html.SelfClosingTagToken:
			if token.DataAtom == atom.Script || token.DataAtom == atom.Style {
				if tokenType == html.StartTagToken {
					skipDepth++
				}
				continue
			}
			if skipDepth > 0 {
				continue
			}
			switch {
			case token.DataAtom == atom.Br:
				out.WriteString("\n")
			case token.DataAtom == atom.Li:
				out.WriteString("\n- ")
			case token.DataAtom == atom.Td || token.DataAtom == atom.Th:
				out.WriteString(" ")
			case token.DataAtom == atom.A:
				if tokenType == html.StartTagToken {
					links = append(links, attribute(token, "href"))
					linkText = append(linkText, "")
				}
			case token.DataAtom == atom.Img:
				source := attribute(token, "src")
				if source != "" {
					out.WriteString("[" + source + "]")
				}
			case blockElements[token.DataAtom]:
				out.WriteString("\n\n")
			}
		case html.EndTagToken:
			if token.DataAtom == atom.Script || token.DataAtom == atom.Style {
				if skipDepth > 0 {
					skipDepth--
				}
				continue
			}
			if skipDepth > 0 {
				continue
			}
			switch {
			case token.DataAtom == atom.A && len(links) > 0:
				href := links[len(links)-1]
				text := strings.TrimSpace(linkText[len(linkText)-1])
				links = links[:len(links)-1]
				linkText = linkText[:len(linkText)-1]
				if href != "" && href != text {
					out.WriteString(" [" + href + "]")
				}
			case token.DataAtom == atom.Li:
				// the next item or the end of the list adds the line break
			case blockElements[token.DataAtom]:
				out.WriteString("\n\n")
			}
		case html.TextToken:
			if skipDepth > 0 {
				continue
			}
			text := strings.ReplaceAll(token.Data, " ", " ")
			text = strings.ReplaceAll(text, "\r\n", "\n")
			text = strings.ReplaceAll(text, "\n", " ")
			text = strings.ReplaceAll(text, "\t", " ")
			out.WriteString(text)
			if len(linkText) > 0 {
				linkText[len(linkText)-1] += text
			}
		}
	}

	text := out.String()
	text = repeatedSpace.ReplaceAllString(text, " ")
	text = trailingLineSpace.ReplaceAllString(text, "\n")
	text = leadingLineSpace.ReplaceAllString(text, "\n")
	text = extraBlankLines.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}

func attribute(token html.Token, name string) string {
	for _, attr := range token.Attr {
		if attr.Key == name {
			return strings.TrimSpace(attr.Val)
		}
	}
	return ""
}

// UnmarshalJSON replaces the server's body_plain_text with text derived from
// the HTML body, because the server value can be truncated.
func (c *Comment) UnmarshalJSON(data []byte) error {
	type comment Comment
	var decoded comment
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*c = Comment(decoded)
	if c.Body != "" {
		c.BodyPlainText = PlainTextFromHTML(c.Body)
	}
	return nil
}

// UnmarshalJSON replaces the server's body_plain_text with text derived from
// the HTML body, because the server value can be truncated.
func (t *Task) UnmarshalJSON(data []byte) error {
	type task Task
	var decoded task
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*t = Task(decoded)
	if t.Body != "" {
		t.BodyPlainText = PlainTextFromHTML(t.Body)
	}
	return nil
}
