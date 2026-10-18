package media

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

func ExtractThumbnail(ctx context.Context, inputPath string, outputPath string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-y", "-ss", "00:00:02", "-i", inputPath, "-frames:v", "1", outputPath)
	_, err := cmd.Output()
	if err != nil {
		return err
	}
	return nil
}

type HLSProfile struct {
	Name         string // "360p", "720p", "1080p"
	Width        int
	Height       int
	VideoBitrate string // "800k", "2500k"
	AudioBitrate string // "96k", "128k"
}

var DefaultProfiles = []HLSProfile{
	{Name: "360p", Width: 640, Height: 360, VideoBitrate: "800k", AudioBitrate: "96k"},
	{Name: "720p", Width: 1280, Height: 720, VideoBitrate: "2500k", AudioBitrate: "128k"},
	{Name: "1080p", Width: 1920, Height: 1080, VideoBitrate: "5000k", AudioBitrate: "192k"},
}

/*
If video height is greater than profile height return those profiles
*/
func getProfilesForVideo(videoHeight int) []HLSProfile {
	var profiles []HLSProfile

	for _, profile := range DefaultProfiles {
		if videoHeight >= profile.Height {
			profiles = append(profiles, profile)
		}
	}
	return profiles
}

func transcodeRendition(ctx context.Context, inputPath string, outputDir string, profile HLSProfile) error {
	// Create subfolder
	err := os.MkdirAll(filepath.Join(outputDir, profile.Name), 0755)
	if err != nil {
		return err
	}
	// Set playlist path
	playlistPath := filepath.Join(outputDir, profile.Name, "playlist.m3u8")
	// Set file name tempalte
	fileNameTemplate := filepath.Join(outputDir, profile.Name, "segment_%03d.ts")

	cmd := exec.CommandContext(ctx, "ffmpeg", "-y",
		"-i", inputPath,
		"-vf", fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease", profile.Width, profile.Height),
		"-c:v", "libx264",
		"-b:v", profile.VideoBitrate,
		"-g", "48",
		"-keyint_min", "48",
		"-sc_threshold", "0",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-hls_segment_filename", fileNameTemplate,
		playlistPath,
	)
	output, err := cmd.Output()
	if err != nil {
		return err
	}

	slog.Info("Generated transcoding", "output", output)
	return nil
}

func writeMasterPlaylist(outputDir string, profiles []HLSProfile) error {
	content := "#EXTM3U\n#EXT-X-VERSION:3\n"
	for _, p := range profiles {
		bandwidth := strings.Replace(p.VideoBitrate, "k", "000", -1)
		content += fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%s,RESOLUTION=%dx%d\n%s/playlist.m3u8\n", bandwidth, p.Width, p.Height, p.Name)
	}

	masterPath := filepath.Join(outputDir, "master.m3u8")
	err := os.WriteFile(masterPath, []byte(content), 0644)

	return err
}

func TranscodeHLS(ctx context.Context, inputPath string, outputDir string, metadata *VideoMetadata) error {
	profiles := getProfilesForVideo(metadata.Height)

	if len(profiles) == 0 {
		profiles = append(profiles, DefaultProfiles[0]) // Append 360p
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(profiles))

	for _, profile := range profiles {
		wg.Add(1)
		go func(profile HLSProfile) {
			defer wg.Done()

			slog.Info("Started transcoding", "profileName", profile.Name)
			if err := transcodeRendition(ctx, inputPath, outputDir, profile); err != nil {
				errChan <- fmt.Errorf("failed to transcode %s: %w", profile.Name, err)
			}
			slog.Info("Ended transcoding", "profileName", profile.Name)
		}(profile)
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			return err
		}
	}

	if err := writeMasterPlaylist(outputDir, profiles); err != nil {
		return fmt.Errorf("failed to write master playlist: %w", err)
	}
	return nil
}
