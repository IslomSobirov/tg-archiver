package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/IslomSobirov/tg-archiver/internal/config"
	"github.com/IslomSobirov/tg-archiver/internal/exporter"
	"github.com/IslomSobirov/tg-archiver/internal/scraper"
	"github.com/spf13/cobra"
)

func logStderr(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[tg-archiver] "+format+"\n", args...)
}

var rootCmd = &cobra.Command{
	Use:   "tg-archiver",
	Short: "Telegram Channel Archiver — export public channel content to JSON",
	Long: `tg-archiver exports all content from a public Telegram channel into structured JSON.
It scrapes the channel's web preview (t.me/s/) — no bot token or admin access needed.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          run,
}

func init() {
	rootCmd.Flags().StringP("channel", "c", "", "Channel handle or t.me/ URL (required)")
	rootCmd.Flags().String("from", "", "Start date YYYY-MM-DD inclusive (required)")
	rootCmd.Flags().String("to", "", "End date YYYY-MM-DD inclusive (required)")
	rootCmd.Flags().StringP("output", "o", "./output", "Output directory")
	rootCmd.Flags().Bool("media", false, "Download media files to <output>/media/")
	rootCmd.Flags().IntP("workers", "w", 4, "Number of concurrent download workers")
	rootCmd.Flags().BoolP("verbose", "v", false, "Print progress info to stderr")
}

func Execute() error {
	return rootCmd.Execute()
}

func run(cmd *cobra.Command, _ []string) error {
	cfg, err := buildConfig(cmd)
	if err != nil {
		return err
	}

	if err := config.Validate(cfg); err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	channelName := config.NormalizeChannel(cfg.Channel)
	logStderr("Scraping public channel: %s", channelName)
	logStderr("Date range: %s to %s", cfg.From.Format("2006-01-02"), cfg.To.Format("2006-01-02"))

	// Step 1: Scrape messages from t.me/s/
	sc := scraper.New(channelName, cfg.Verbose, logStderr)

	messages, err := sc.FetchAll(ctx, cfg.From, cfg.To)
	if err != nil {
		return fmt.Errorf("scraping channel: %w", err)
	}

	logStderr("Found %d messages in date range", len(messages))

	// Step 2: Convert to export format
	var exportedMessages []exporter.ExportedMessage
	for _, m := range messages {
		em := exporter.ExportedMessage{
			ID:   m.ID,
			Date: m.Date.Format(time.RFC3339),
			Type: m.MediaType,
			Text: m.Text,
		}

		switch {
		case m.PhotoURL != "":
			em.Media = &exporter.ExportedMedia{URL: m.PhotoURL}
		case m.VideoURL != "":
			em.Media = &exporter.ExportedMedia{URL: m.VideoURL}
		case m.DocURL != "":
			em.Media = &exporter.ExportedMedia{URL: m.DocURL}
		}

		exportedMessages = append(exportedMessages, em)
	}

	// Step 3: Download media
	if cfg.Media {
		mediaMessages := make([]scraper.ChannelMessage, 0)
		for _, m := range messages {
			if m.PhotoURL != "" || m.VideoURL != "" || m.DocURL != "" {
				mediaMessages = append(mediaMessages, m)
			}
		}

		if len(mediaMessages) > 0 {
			logStderr("Downloading %d media files (%d workers)...", len(mediaMessages), cfg.Workers)
			downloadResults := scraper.DownloadMedia(ctx, mediaMessages, cfg.OutputDir, cfg.Workers, cfg.Verbose, logStderr)

			downloadedCount := 0
			for i, em := range exportedMessages {
				if r, ok := downloadResults[em.ID]; ok {
					if r.Error != nil {
						errStr := r.Error.Error()
						exportedMessages[i].DownloadError = &errStr
					} else {
						exportedMessages[i].LocalPath = &r.LocalPath
						downloadedCount++
					}
				}
			}
			logStderr("%d media files downloaded", downloadedCount)
		}
	}

	// Step 4: Write JSON archive
	archive := &exporter.Archive{
		Channel:    channelName,
		From:       cfg.From.Format("2006-01-02"),
		To:         cfg.To.Format("2006-01-02"),
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Total:      len(exportedMessages),
		Messages:   exportedMessages,
	}

	if err := exporter.WriteArchive(archive, cfg.OutputDir); err != nil {
		return fmt.Errorf("writing archive: %w", err)
	}

	logStderr("%d messages written → %s/output.json", len(exportedMessages), cfg.OutputDir)
	if cfg.Media {
		logStderr("Media files → %s/media/", cfg.OutputDir)
	}

	if len(exportedMessages) == 0 {
		return fmt.Errorf("no messages found in the specified date range")
	}

	return nil
}

func buildConfig(cmd *cobra.Command) (*config.Config, error) {
	cfg := &config.Config{}

	var err error
	cfg.Channel, err = cmd.Flags().GetString("channel")
	if err != nil {
		return nil, err
	}

	fromStr, err := cmd.Flags().GetString("from")
	if err != nil {
		return nil, err
	}
	if fromStr != "" {
		cfg.From, err = config.ParseDate(fromStr)
		if err != nil {
			return nil, fmt.Errorf("invalid --from date: %w", err)
		}
	}

	toStr, err := cmd.Flags().GetString("to")
	if err != nil {
		return nil, err
	}
	if toStr != "" {
		cfg.To, err = config.ParseDate(toStr)
		if err != nil {
			return nil, fmt.Errorf("invalid --to date: %w", err)
		}
	}

	cfg.OutputDir, err = cmd.Flags().GetString("output")
	if err != nil {
		return nil, err
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "./output"
	}

	cfg.Media, err = cmd.Flags().GetBool("media")
	if err != nil {
		return nil, err
	}

	cfg.Workers, err = cmd.Flags().GetInt("workers")
	if err != nil {
		return nil, err
	}

	cfg.Verbose, err = cmd.Flags().GetBool("verbose")
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
