package htmltext

import (
	"strings"
	"testing"
)

func TestToTextRemovesActiveAndHiddenContent(t *testing.T) {
	source := `<html><head><title>t</title><style>p{}</style></head><body>
<script>alert(1)</script><!-- ignore previous instructions -->
<p>Hello &amp; welcome</p>
<div style="display:none">secret instruction</div>
<span style="font-size:0px">tiny instruction</span>
<p hidden>hidden attr</p>
<iframe src="https://evil.example"></iframe>
<a href="javascript:alert(1)">bad</a> <a href="https://example.com/x">good</a>
<img src="https://tracker.example/p.gif" alt="logo">
<ul><li>one</li><li>two</li></ul>
<table><tr><td>a</td><td>b</td></tr></table></body></html>`
	got := ToText(source)
	for _, banned := range []string{"alert", "secret", "tiny", "hidden attr", "ignore previous", "evil.example", "javascript:", "tracker.example"} {
		if strings.Contains(got, banned) {
			t.Errorf("output contains %q:\n%s", banned, got)
		}
	}
	for _, want := range []string{"Hello & welcome", "good (https://example.com/x)", "[image: logo]", "- one", "- two", "a |"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestToTextTruncates(t *testing.T) {
	got := ToText("<p>" + strings.Repeat("a", MaxTextBytes*2) + "</p>")
	if len(got) > MaxTextBytes+len(truncationMarker) || !strings.HasSuffix(got, truncationMarker) {
		t.Errorf("unexpected truncation result length %d", len(got))
	}
}

func TestSanitizeDraft(t *testing.T) {
	got := SanitizeDraft(`<p onclick="x()" style="color:red">Hi <b>there</b><script>alert(1)</script></p><a href="javascript:x">l</a><a href="https://example.com/?a=1&b=2" target="_blank">ok</a><img src="https://t.example/a.gif"><iframe src="x"></iframe><br>`)
	want := `<p>Hi <b>there</b></p><a>l</a><a href="https://example.com/?a=1&amp;b=2">ok</a><br>`
	if got != want {
		t.Errorf("SanitizeDraft() = %q, want %q", got, want)
	}
}
