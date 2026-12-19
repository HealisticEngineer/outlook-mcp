package outlook

import (
	"time"

	"github.com/HealisticEngineer/outlook-mcp/htmltext"
)

type Email struct {
	ID       string    `json:"id"`
	Subject  string    `json:"subject"`
	Sender   string    `json:"sender"`
	Received time.Time `json:"received"`
	Body     string    `json:"body"`
	IsUnread bool      `json:"is_unread"`
}

type EmailSummary struct {
	ID       string    `json:"id"`
	Subject  string    `json:"subject"`
	Sender   string    `json:"sender"`
	Received time.Time `json:"received"`
	IsUnread bool      `json:"is_unread"`
}

type UnreadListParams struct {
	Limit  int
	Offset int
}

type SearchParams struct {
	Query     string    `json:"query"`
	Sender    string    `json:"sender"`
	StartDate time.Time `json:"start_date"`
}

type DraftParams struct {
	To       string `json:"to"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	HTMLBody string `json:"html_body"`
}

// emailBody prefers the HTML body converted to safe text and falls back to the plain-text body.
func emailBody(htmlBody, plainBody string) string {
	if text := htmltext.ToText(htmlBody); text != "" {
		return text
	}
	return plainBody
}

type ReplyParams struct {
	EmailID string `json:"email_id"`
	Body    string `json:"body"`
}
