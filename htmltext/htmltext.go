// Package htmltext converts untrusted HTML to plain text and sanitizes HTML drafts.
package htmltext

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MaxTextBytes bounds converted output so a huge message cannot flood the model.
const MaxTextBytes = 200 * 1024

const truncationMarker = "\n[content truncated]"

var (
	droppedTags = map[atom.Atom]bool{
		atom.Script: true, atom.Style: true, atom.Head: true, atom.Iframe: true, atom.Object: true,
		atom.Embed: true, atom.Form: true, atom.Input: true, atom.Button: true, atom.Select: true,
		atom.Textarea: true, atom.Svg: true, atom.Math: true, atom.Noscript: true, atom.Template: true,
		atom.Title: true, atom.Meta: true, atom.Link: true, atom.Applet: true, atom.Frame: true, atom.Frameset: true,
	}
	blockTags = map[atom.Atom]bool{
		atom.P: true, atom.Div: true, atom.Section: true, atom.Article: true, atom.Header: true, atom.Footer: true,
		atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
		atom.Ul: true, atom.Ol: true, atom.Table: true, atom.Blockquote: true, atom.Pre: true, atom.Hr: true,
	}
	hiddenStyle = regexp.MustCompile(`(?i)display\s*:\s*none|visibility\s*:\s*(hidden|collapse)|mso-hide\s*:\s*all|font-size\s*:\s*0(\.0+)?(px|pt|em|rem|%)?\s*(;|$)|opacity\s*:\s*0(\.0+)?\s*(;|$)|(?:max-)?(?:height|width)\s*:\s*0(px|pt|em)?\s*(;|$)`)
	blankLines  = regexp.MustCompile(`\n{3,}`)
	spaceRuns   = regexp.MustCompile(`[ \t\f\r\x{00A0}]+`)
)

// ToText converts HTML into readable plain text, omitting active and hidden content.
func ToText(source string) string {
	root, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return ""
	}
	var builder strings.Builder
	renderText(&builder, root, false)
	text := strings.ReplaceAll(builder.String(), "\u00a0", " ")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(spaceRuns.ReplaceAllString(line, " "))
	}
	text = strings.TrimSpace(blankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
	if len(text) > MaxTextBytes {
		text = strings.ToValidUTF8(text[:MaxTextBytes], "") + truncationMarker
	}
	return text
}

func isHidden(node *html.Node) bool {
	for _, attr := range node.Attr {
		switch strings.ToLower(attr.Key) {
		case "hidden":
			return true
		case "style":
			if hiddenStyle.MatchString(attr.Val) {
				return true
			}
		}
	}
	return false
}

func attribute(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, key) {
			return attr.Val
		}
	}
	return ""
}

func safeURL(raw string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto":
		return parsed.String(), true
	}
	return "", false
}

func renderText(builder *strings.Builder, node *html.Node, inPre bool) {
	switch node.Type {
	case html.TextNode:
		if inPre {
			builder.WriteString(node.Data)
		} else {
			builder.WriteString(strings.Join(strings.Fields(node.Data), " "))
			if len(node.Data) > 0 && strings.TrimSpace(node.Data[len(node.Data)-1:]) == "" {
				builder.WriteString(" ")
			}
		}
		return
	case html.CommentNode, html.DoctypeNode, html.RawNode:
		return
	case html.ElementNode:
		if droppedTags[node.DataAtom] || isHidden(node) {
			return
		}
	}

	element := node.Type == html.ElementNode
	block := element && blockTags[node.DataAtom]
	if block {
		builder.WriteString("\n\n")
	}
	if element {
		switch node.DataAtom {
		case atom.Br:
			builder.WriteString("\n")
		case atom.Li:
			builder.WriteString("\n- ")
		case atom.Tr:
			builder.WriteString("\n")
		case atom.Td, atom.Th:
			builder.WriteString(" | ")
		case atom.Img:
			if alt := strings.TrimSpace(attribute(node, "alt")); alt != "" {
				fmt.Fprintf(builder, "[image: %s]", alt)
			} else {
				builder.WriteString("[image]")
			}
			return
		case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
			builder.WriteString("# ")
		case atom.Blockquote:
			builder.WriteString("> ")
		}
	}

	childPre := inPre || (element && node.DataAtom == atom.Pre)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		renderText(builder, child, childPre)
	}

	if element && node.DataAtom == atom.A {
		if link, ok := safeURL(attribute(node, "href")); ok {
			fmt.Fprintf(builder, " (%s)", link)
		}
	}
	if block {
		builder.WriteString("\n\n")
	}
}

var allowedDraftTags = map[atom.Atom]bool{
	atom.P: true, atom.Br: true, atom.B: true, atom.Strong: true, atom.I: true, atom.Em: true, atom.U: true,
	atom.Ul: true, atom.Ol: true, atom.Li: true, atom.A: true, atom.Blockquote: true,
	atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.Pre: true, atom.Code: true,
	atom.Table: true, atom.Thead: true, atom.Tbody: true, atom.Tr: true, atom.Td: true, atom.Th: true,
	atom.Div: true, atom.Span: true,
}

var voidDraftTags = map[atom.Atom]bool{atom.Br: true}

// SanitizeDraft reduces HTML to an allowlist of formatting tags. Every attribute except a safe
// http, https, or mailto href is removed, and disallowed elements keep only their text.
func SanitizeDraft(source string) string {
	root, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return ""
	}
	var builder strings.Builder
	sanitizeNode(&builder, root)
	return strings.TrimSpace(builder.String())
}

func sanitizeNode(builder *strings.Builder, node *html.Node) {
	switch node.Type {
	case html.TextNode:
		builder.WriteString(html.EscapeString(node.Data))
		return
	case html.ElementNode:
		if droppedTags[node.DataAtom] {
			return
		}
	case html.DocumentNode:
	default:
		return
	}

	allowed := node.Type == html.ElementNode && allowedDraftTags[node.DataAtom]
	tag := ""
	if allowed {
		tag = node.DataAtom.String()
		builder.WriteString("<" + tag)
		if node.DataAtom == atom.A {
			if link, ok := safeURL(attribute(node, "href")); ok {
				builder.WriteString(` href="` + html.EscapeString(link) + `"`)
			}
		}
		builder.WriteString(">")
		if voidDraftTags[node.DataAtom] {
			return
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		sanitizeNode(builder, child)
	}
	if allowed {
		builder.WriteString("</" + tag + ">")
	}
}
