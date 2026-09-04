package security

import (
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var allowedElements = map[string]bool{
	"a": true, "b": true, "blockquote": true, "br": true, "caption": true,
	"code": true, "div": true, "em": true, "figcaption": true, "figure": true,
	"h2": true, "h3": true, "h4": true, "hr": true, "i": true, "img": true,
	"li": true, "ol": true, "p": true, "pre": true, "span": true, "strong": true,
	"table": true, "tbody": true, "td": true, "th": true, "thead": true, "tr": true,
	"u": true, "ul": true,
}

var dropWithContent = map[string]bool{
	"applet": true, "embed": true, "iframe": true, "object": true,
	"script": true, "style": true, "template": true,
}

type HTMLCleaner struct{}

func (HTMLCleaner) Sanitize(input string) string {
	return SanitizeHTML(input)
}

func SanitizeHTML(input string) string {
	context := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(input), context)
	if err != nil {
		return ""
	}

	root := &html.Node{Type: html.ElementNode, Data: "div"}
	for _, node := range nodes {
		appendSanitized(root, node)
	}

	var output strings.Builder
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		_ = html.Render(&output, child)
	}
	return output.String()
}

func appendSanitized(parent, source *html.Node) {
	switch source.Type {
	case html.TextNode:
		parent.AppendChild(&html.Node{Type: html.TextNode, Data: source.Data})
	case html.ElementNode:
		name := strings.ToLower(source.Data)
		if dropWithContent[name] {
			return
		}
		if !allowedElements[name] {
			for child := source.FirstChild; child != nil; child = child.NextSibling {
				appendSanitized(parent, child)
			}
			return
		}

		target := &html.Node{Type: html.ElementNode, Data: name}
		target.Attr = sanitizeAttributes(name, source.Attr)
		parent.AppendChild(target)
		for child := source.FirstChild; child != nil; child = child.NextSibling {
			appendSanitized(target, child)
		}
	}
}

func sanitizeAttributes(element string, attributes []html.Attribute) []html.Attribute {
	result := make([]html.Attribute, 0, len(attributes)+1)
	for _, attribute := range attributes {
		name := strings.ToLower(attribute.Key)
		value := strings.TrimSpace(attribute.Val)
		switch {
		case element == "a" && name == "href" && safeURL(value, false):
			result = append(result, html.Attribute{Key: "href", Val: value})
		case element == "a" && name == "title":
			result = append(result, html.Attribute{Key: "title", Val: value})
		case element == "a" && name == "target" && value == "_blank":
			result = append(result,
				html.Attribute{Key: "target", Val: "_blank"},
				html.Attribute{Key: "rel", Val: "noopener noreferrer"},
			)
		case element == "img" && name == "src" && safeURL(value, true):
			result = append(result, html.Attribute{Key: "src", Val: value})
		case element == "img" && (name == "alt" || name == "title"):
			result = append(result, html.Attribute{Key: name, Val: value})
		case element == "img" && name == "data-size" && safeImageSize(value):
			result = append(result, html.Attribute{Key: "data-size", Val: value})
		case element == "img" && (name == "width" || name == "height") && safeImageDimension(value):
			result = append(result, html.Attribute{Key: name, Val: value})
		case (element == "td" || element == "th") && (name == "colspan" || name == "rowspan"):
			result = append(result, html.Attribute{Key: name, Val: value})
		}
	}
	return result
}

func safeImageSize(value string) bool {
	switch value {
	case "25", "50", "75", "100":
		return true
	default:
		return false
	}
}

func safeImageDimension(value string) bool {
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	dimension, err := strconv.Atoi(value)
	return err == nil && dimension > 0 && dimension <= 4000
}

func safeURL(value string, image bool) bool {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return true
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if parsed.Scheme == "https" || (parsed.Scheme == "http" && !image) {
		return true
	}
	return !image && (parsed.Scheme == "mailto" || parsed.Scheme == "tel")
}
