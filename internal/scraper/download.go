package scraper

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// DownloadResult holds the outcome of a single media download.
type DownloadResult struct {
	MessageID int
	LocalPath string // relative path, e.g. "media/photo_123.jpg"
	Error     error
}

// DownloadMedia downloads media files for the given messages concurrently.
func DownloadMedia(ctx context.Context, messages []ChannelMessage, outputDir string, workers int, verbose bool, log Logger) map[int]DownloadResult {
	mediaDir := filepath.Join(outputDir, "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		results := make(map[int]DownloadResult)
		for _, m := range messages {
			if mediaURL(m) != "" {
				results[m.ID] = DownloadResult{MessageID: m.ID, Error: err}
			}
		}
		return results
	}

	var mu sync.Mutex
	results := make(map[int]DownloadResult)
	client := &http.Client{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(workers)

	for _, m := range messages {
		m := m
		url := mediaURL(m)
		if url == "" {
			continue
		}

		g.Go(func() error {
			result := downloadOne(ctx, client, m, mediaDir)
			mu.Lock()
			results[m.ID] = result
			mu.Unlock()

			if verbose {
				if result.Error != nil {
					log("  Warning: failed to download media for message %d: %v", m.ID, result.Error)
				} else {
					log("  Downloaded %s", result.LocalPath)
				}
			}
			return nil
		})
	}

	_ = g.Wait()
	return results
}

func mediaURL(m ChannelMessage) string {
	switch {
	case m.PhotoURL != "":
		return m.PhotoURL
	case m.VideoURL != "":
		return m.VideoURL
	case m.DocURL != "":
		return m.DocURL
	default:
		return ""
	}
}

func downloadOne(ctx context.Context, client *http.Client, m ChannelMessage, mediaDir string) DownloadResult {
	result := DownloadResult{MessageID: m.ID}
	url := mediaURL(m)

	retryDelays := []time.Duration{0, 2 * time.Second, 5 * time.Second}
	for attempt, delay := range retryDelays {
		if delay > 0 {
			select {
			case <-ctx.Done():
				result.Error = ctx.Err()
				return result
			case <-time.After(delay):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			result.Error = fmt.Errorf("creating request: %w", err)
			return result
		}

		resp, err := client.Do(req)
		if err != nil {
			if attempt < len(retryDelays)-1 {
				continue
			}
			result.Error = fmt.Errorf("downloading: %w", err)
			return result
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			_ = resp.Body.Close()
			if attempt < len(retryDelays)-1 {
				continue
			}
			result.Error = fmt.Errorf("HTTP 429 rate limited (retries exhausted)")
			return result
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			result.Error = fmt.Errorf("HTTP %d", resp.StatusCode)
			return result
		}

		ext := extensionFromResponse(resp, m)
		filename := fmt.Sprintf("%s_%d.%s", m.MediaType, m.ID, ext)
		localPath := filepath.Join(mediaDir, filename)

		f, err := os.Create(localPath)
		if err != nil {
			_ = resp.Body.Close()
			result.Error = fmt.Errorf("creating file: %w", err)
			return result
		}

		if _, err := io.Copy(f, resp.Body); err != nil {
			_ = f.Close()
			_ = resp.Body.Close()
			_ = os.Remove(localPath)
			if attempt < len(retryDelays)-1 {
				continue
			}
			result.Error = fmt.Errorf("writing file: %w", err)
			return result
		}
		_ = f.Close()
		_ = resp.Body.Close()

		result.LocalPath = filepath.Join("media", filename)
		return result
	}

	return result
}

// extensionFromResponse picks a file extension from Content-Type or URL path,
// falling back to a default based on media type.
func extensionFromResponse(resp *http.Response, m ChannelMessage) string {
	// Try Content-Type header first
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		exts, _ := mime.ExtensionsByType(ct)
		if len(exts) > 0 {
			return exts[0][1:] // strip leading dot
		}
	}

	// Try URL file extension
	if ext := path.Ext(resp.Request.URL.Path); ext != "" {
		return ext[1:] // strip leading dot
	}

	// Fallback by media type
	switch m.MediaType {
	case "photo":
		return "jpg"
	case "video":
		return "mp4"
	default:
		return "bin"
	}
}
