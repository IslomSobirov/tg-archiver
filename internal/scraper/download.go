package scraper

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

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
	ext := extensionForMedia(m)
	filename := fmt.Sprintf("%s_%d.%s", m.MediaType, m.ID, ext)
	localPath := filepath.Join(mediaDir, filename)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		result.Error = fmt.Errorf("creating request: %w", err)
		return result
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("downloading: %w", err)
		return result
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Errorf("HTTP %d", resp.StatusCode)
		return result
	}

	f, err := os.Create(localPath)
	if err != nil {
		result.Error = fmt.Errorf("creating file: %w", err)
		return result
	}

	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(localPath)
		result.Error = fmt.Errorf("writing file: %w", err)
		return result
	}
	_ = f.Close()

	result.LocalPath = filepath.Join("media", filename)
	return result
}

func extensionForMedia(m ChannelMessage) string {
	switch m.MediaType {
	case "photo":
		return "jpg"
	case "video":
		return "mp4"
	case "document":
		return "bin"
	default:
		return "bin"
	}
}
