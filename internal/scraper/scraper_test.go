package scraper

import (
	"testing"
	"time"
)

func TestParseMessages_Basic(t *testing.T) {
	html := `
<div class="tgme_widget_message_wrap">
  <div class="tgme_widget_message" data-post="testchannel/42">
    <time datetime="2024-03-15T10:30:00+00:00"></time>
    <div class="tgme_widget_message_text" dir="auto">Hello, world!</div></div>
  </div>
</div>`

	msgs, err := parseMessages(html)
	if err != nil {
		t.Fatalf("parseMessages returned error: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}

	msg := msgs[0]
	if msg.ID != 42 {
		t.Errorf("expected ID 42, got %d", msg.ID)
	}
	if msg.Text != "Hello, world!" {
		t.Errorf("expected text 'Hello, world!', got %q", msg.Text)
	}
	if msg.MediaType != "text" {
		t.Errorf("expected type 'text', got %q", msg.MediaType)
	}
	expectedDate := time.Date(2024, 3, 15, 10, 30, 0, 0, time.UTC)
	if !msg.Date.Equal(expectedDate) {
		t.Errorf("expected date %v, got %v", expectedDate, msg.Date)
	}
}

func TestParseMessages_WithPhoto(t *testing.T) {
	html := `
<div class="tgme_widget_message" data-post="ch/100">
  <time datetime="2024-01-01T00:00:00+00:00"></time>
  <div class="tgme_widget_message_text" dir="auto">Photo caption</div></div>
  <div style="background-image:url('https://cdn.telegram.org/photo.jpg')"></div>
</div>`

	msgs, err := parseMessages(html)
	if err != nil {
		t.Fatalf("parseMessages returned error: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].PhotoURL != "https://cdn.telegram.org/photo.jpg" {
		t.Errorf("expected photo URL, got %q", msgs[0].PhotoURL)
	}
	if msgs[0].MediaType != "photo" {
		t.Errorf("expected type 'photo', got %q", msgs[0].MediaType)
	}
}

func TestParseMessages_MultipleMessages(t *testing.T) {
	html := `
<div class="tgme_widget_message" data-post="ch/10">
  <time datetime="2024-01-01T00:00:00+00:00"></time>
  <div class="tgme_widget_message_text" dir="auto">First</div></div>
</div>
<div class="tgme_widget_message" data-post="ch/11">
  <time datetime="2024-01-02T00:00:00+00:00"></time>
  <div class="tgme_widget_message_text" dir="auto">Second</div></div>
</div>`

	msgs, err := parseMessages(html)
	if err != nil {
		t.Fatalf("parseMessages returned error: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Text != "First" {
		t.Errorf("expected 'First', got %q", msgs[0].Text)
	}
	if msgs[1].Text != "Second" {
		t.Errorf("expected 'Second', got %q", msgs[1].Text)
	}
}

func TestParseMessages_Empty(t *testing.T) {
	msgs, err := parseMessages("<html><body>No messages here</body></html>")
	if err != nil {
		t.Fatalf("parseMessages returned error: %v", err)
	}
	if msgs != nil {
		t.Errorf("expected nil, got %d messages", len(msgs))
	}
}

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain text",
			input: "hello world",
			want:  "hello world",
		},
		{
			name:  "br tags to newlines",
			input: "line1<br>line2<br/>line3<br />line4",
			want:  "line1\nline2\nline3\nline4",
		},
		{
			name:  "strip tags",
			input: "<b>bold</b> and <i>italic</i>",
			want:  "bold and italic",
		},
		{
			name:  "decode entities",
			input: "&amp; &lt; &gt; &quot; &#39; &nbsp;",
			want:  "& < > \" '",
		},
		{
			name:  "nested tags",
			input: "<div><a href=\"url\">link</a> text</div>",
			want:  "link text",
		},
		{
			name:  "trim whitespace",
			input: "  \n  hello  \n  ",
			want:  "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripHTML(tt.input)
			if got != tt.want {
				t.Errorf("stripHTML(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
