package riidoaiserver

import (
	"strings"

	"golang.org/x/net/html"
)

func threadMessageDeniesToolApproval(body string) bool {
	tokens := html.NewTokenizer(strings.NewReader(body))
	for kind := tokens.Next(); kind != html.ErrorToken; kind = tokens.Next() {
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		tag, _ := tokens.TagName()
		switch string(tag) {
		case "blockquote", "q", "pre", "code":
			return false
		}
	}
	text := strings.ToLower(strings.Join(strings.Fields(toolApprovalMessageText(body)), " "))
	switch strings.TrimRight(text, ".!。") {
	case "거절합니다", "deny", "reject":
		return true
	default:
		return false
	}
}
