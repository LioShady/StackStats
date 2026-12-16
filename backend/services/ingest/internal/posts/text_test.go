package posts

import "testing"

func TestPlainTextStripsEscapedHTML(t *testing.T) {
	got := PlainText("&lt;p&gt;a &gt; b &lt;row fake=&quot;no&quot;/&gt;&lt;/p&gt;", 100)
	if got != "a > b" {
		t.Fatalf("plain text: %q", got)
	}
}

func TestClipKeepsTitleAndCapsBody(t *testing.T) {
	got := Clip("How do I exit?", "one two three four", 18)
	if got != "How do I exit?\none" {
		t.Fatalf("clip: %q", got)
	}
}
