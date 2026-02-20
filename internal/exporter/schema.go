package exporter

// Archive is the top-level JSON output structure.
type Archive struct {
	Channel    string            `json:"channel"`
	From       string            `json:"from"`
	To         string            `json:"to"`
	ExportedAt string            `json:"exported_at"`
	Total      int               `json:"total"`
	Messages   []ExportedMessage `json:"messages"`
}

// ExportedMessage represents a single message in the archive.
type ExportedMessage struct {
	ID            int            `json:"id"`
	Date          string         `json:"date"`
	Type          string         `json:"type"`
	Text          string         `json:"text,omitempty"`
	Media         *ExportedMedia `json:"media,omitempty"`
	LocalPath     *string        `json:"local_path"`
	DownloadError *string        `json:"download_error,omitempty"`
}

// ExportedMedia holds media metadata.
type ExportedMedia struct {
	URL string `json:"url,omitempty"`
}
