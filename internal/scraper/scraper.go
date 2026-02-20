package scraper

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Logger is a function that logs messages.
type Logger func(format string, args ...interface{})

// ChannelMessage represents a message scraped from a public channel.
type ChannelMessage struct {
	ID        int
	Date      time.Time
	Text      string
	PhotoURL  string // direct URL to the photo (if any)
	VideoURL  string // direct URL to the video (if any)
	DocURL    string // direct URL to a document (if any)
	MediaType string // "text", "photo", "video", "document", etc.
}

// Scraper fetches messages from public Telegram channels via t.me/s/.
type Scraper struct {
	client  *http.Client
	channel string
	verbose bool
	log     Logger
}

// New creates a Scraper for the given channel handle (without @).
func New(channel string, verbose bool, log Logger) *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		channel: channel,
		verbose: verbose,
		log:     log,
	}
}

// FetchPage fetches a page of messages with retry on transient errors.
// If before > 0, fetches messages older than that ID.
func (s *Scraper) FetchPage(ctx context.Context, before int) ([]ChannelMessage, error) {
	url := fmt.Sprintf("https://t.me/s/%s", s.channel)
	if before > 0 {
		url += fmt.Sprintf("?before=%d", before)
	}

	if s.verbose {
		s.log("  Fetching %s", url)
	}

	var body []byte
	retryDelays := []time.Duration{0, 2 * time.Second, 5 * time.Second}
	for attempt, delay := range retryDelays {
		if delay > 0 {
			s.log("  Retry %d/%d after %s...", attempt, len(retryDelays)-1, delay)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

		resp, err := s.client.Do(req)
		if err != nil {
			if attempt < len(retryDelays)-1 {
				continue
			}
			return nil, fmt.Errorf("fetching page: %w", err)
		}

		b, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests {
			if attempt < len(retryDelays)-1 {
				continue
			}
			return nil, fmt.Errorf("HTTP 429 rate limited (retries exhausted)")
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d fetching channel page", resp.StatusCode)
		}
		if readErr != nil {
			if attempt < len(retryDelays)-1 {
				continue
			}
			return nil, fmt.Errorf("reading response: %w", readErr)
		}

		body = b
		break
	}

	return parseMessages(string(body))
}

// FetchAll fetches all messages in the given date range by paginating
// through t.me/s/ pages.
func (s *Scraper) FetchAll(ctx context.Context, from, to time.Time) ([]ChannelMessage, error) {
	fromStart := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toEnd := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC)

	var allMessages []ChannelMessage
	seen := make(map[int]bool)
	before := 0
	pageNum := 0

	for {
		pageNum++
		select {
		case <-ctx.Done():
			return allMessages, ctx.Err()
		default:
		}

		s.log("  Fetching page %d (before=%d)...", pageNum, before)

		msgs, err := s.FetchPage(ctx, before)
		if err != nil {
			return allMessages, fmt.Errorf("page %d: %w", pageNum, err)
		}

		if len(msgs) == 0 {
			s.log("  No more messages found")
			break
		}

		// Find the oldest message ID on this page for next pagination
		oldestID := msgs[0].ID
		for _, m := range msgs {
			if m.ID < oldestID {
				oldestID = m.ID
			}
		}

		// Guard against infinite loop: if pagination didn't advance, stop
		if before > 0 && oldestID >= before {
			s.log("  Pagination stuck at ID %d, stopping", oldestID)
			break
		}

		// Filter by date range and collect (dedup by ID)
		reachedBefore := false
		for _, m := range msgs {
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true

			// Skip messages where date parsing failed
			if m.Date.IsZero() {
				continue
			}
			if m.Date.After(toEnd) {
				continue
			}
			if m.Date.Before(fromStart) {
				reachedBefore = true
				continue
			}
			allMessages = append(allMessages, m)
		}

		s.log("  Page %d: %d messages, oldest ID %d, oldest date %s",
			pageNum, len(msgs), oldestID, msgs[len(msgs)-1].Date.Format("2006-01-02"))

		if reachedBefore {
			s.log("  Reached messages before date range, stopping")
			break
		}

		// Paginate
		before = oldestID
		time.Sleep(200 * time.Millisecond) // polite delay
	}

	return allMessages, nil
}

// --- HTML parsing ---
// We parse the t.me/s/ HTML without a full HTML parser, using regex.
// The HTML structure is consistent enough for this approach.

var (
	// Find all data-post values and then extract nearby content
	dataPostRe = regexp.MustCompile(`data-post="([^/]+)/(\d+)"`)

	// Extract datetime from <time datetime="...">
	datetimeRe = regexp.MustCompile(`<time[^>]*datetime="([^"]+)"`)

	// Extract message text — use a non-greedy match that stops at the closing div
	// but avoids crossing into nested message blocks
	textRe = regexp.MustCompile(`(?s)<div class="tgme_widget_message_text[^"]*"[^>]*>(.*?)</div>\s*</div>`)

	// Extract photo background image URL
	photoRe = regexp.MustCompile(`background-image:url\('([^']+)'\)`)

	// Extract video source
	videoRe = regexp.MustCompile(`<video[^>]*src="([^"]+)"`)

	// Extract document link
	docLinkRe = regexp.MustCompile(`<a class="tgme_widget_message_document_wrap"[^>]*href="([^"]+)"`)

	// stripHTML helpers (pre-compiled to avoid recompilation per call)
	brRe       = regexp.MustCompile(`<br\s*/?\s*>`)
	htmlTagsRe = regexp.MustCompile(`<[^>]+>`)
)

func parseMessages(html string) ([]ChannelMessage, error) {
	// Split HTML into message sections using data-post markers
	// Find all message boundaries
	posts := dataPostRe.FindAllStringSubmatchIndex(html, -1)
	if len(posts) == 0 {
		return nil, nil
	}

	var messages []ChannelMessage

	for i, loc := range posts {
		idStr := html[loc[4]:loc[5]]

		msgID, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}

		// Determine the section of HTML for this message
		start := loc[0]
		end := len(html)
		if i+1 < len(posts) {
			end = posts[i+1][0]
		}
		section := html[start:end]

		msg := ChannelMessage{
			ID:        msgID,
			MediaType: "text",
		}

		// Extract datetime
		if m := datetimeRe.FindStringSubmatch(section); len(m) > 1 {
			if t, err := time.Parse(time.RFC3339, m[1]); err == nil {
				msg.Date = t.UTC()
			} else if t, err := time.Parse("2006-01-02T15:04:05-07:00", m[1]); err == nil {
				msg.Date = t.UTC()
			}
		}

		// Extract text (strip HTML tags)
		if m := textRe.FindStringSubmatch(section); len(m) > 1 {
			msg.Text = stripHTML(m[1])
		}

		// Extract photo
		if m := photoRe.FindStringSubmatch(section); len(m) > 1 {
			msg.PhotoURL = m[1]
			msg.MediaType = "photo"
		}

		// Extract video
		if m := videoRe.FindStringSubmatch(section); len(m) > 1 {
			msg.VideoURL = m[1]
			msg.MediaType = "video"
		}

		// Extract document
		if m := docLinkRe.FindStringSubmatch(section); len(m) > 1 {
			msg.DocURL = m[1]
			msg.MediaType = "document"
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

// stripHTML removes HTML tags and decodes common entities.
func stripHTML(s string) string {
	s = brRe.ReplaceAllString(s, "\n")
	s = htmlTagsRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(s)
}
