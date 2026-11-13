package media

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func ExtractThumbnail(ctx context.Context, inputPath string, outputPath string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", "-y", "-ss", "00:00:02", "-i", inputPath, "-frames:v", "1", outputPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg thumbnail failed: %w (output: %s)", err, string(out))
	}
	return nil
}

type HLSProfile struct {
	Name         string // "360p", "720p", "1080p"
	Width        int
	Height       int
	VideoBitrate string // "800k", "2500k"
	AudioBitrate string // "96k", "128k"
	MaxRate      string // Must be >= VideoBitrate
	BufSize      string // Typically 2x MaxRate
}

var DefaultProfiles = []HLSProfile{
	{Name: "360p", Width: 640, Height: 360, VideoBitrate: "800k", AudioBitrate: "96k", MaxRate: "900k", BufSize: "1800k"},
	{Name: "720p", Width: 1280, Height: 720, VideoBitrate: "2500k", AudioBitrate: "128k", MaxRate: "2800k", BufSize: "5600k"},
	{Name: "1080p", Width: 1920, Height: 1080, VideoBitrate: "5000k", AudioBitrate: "192k", MaxRate: "5500k", BufSize: "11000k"},
}

func getProfilesForVideo(videoHeight int) []HLSProfile {
	var profiles []HLSProfile
	for _, profile := range DefaultProfiles {
		if videoHeight >= profile.Height {
			profiles = append(profiles, profile)
		}
	}
	if len(profiles) == 0 {
		profiles = append(profiles, DefaultProfiles[0]) // Fallback to 360p
	}
	return profiles
}

func detectVideoEncoder() string {
	if runtime.GOOS == "darwin" {
		return "h264_videotoolbox"
	}
	return "libx264"
}

func buildHLSArgs(profiles []HLSProfile, inputPath string, outputDir string, videoEncoder string) []string {
	args := []string{"-y"}

	if videoEncoder == "h264_videotoolbox" {
		args = append(args, "-hwaccel", "videotoolbox")
	}

	args = append(args, "-i", inputPath)

	// Map video and audio streams once per profile
	for range profiles {
		args = append(args, "-map", "0:v:0", "-map", "0:a:0")
	}

	// Shared codec & pixel format settings
	args = append(args, "-c:v", videoEncoder, "-pix_fmt", "yuv420p", "-c:a", "copy")
	if videoEncoder == "libx264" {
		args = append(args, "-preset", "fast")
	}

	// Per-profile scaling, bitrates, and var_stream_map entries
	var streamMaps []string
	for i, p := range profiles {
		args = append(args,
			fmt.Sprintf("-filter:v:%d", i), fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=ceil(iw/2)*2:ceil(ih/2)*2", p.Width, p.Height),
			fmt.Sprintf("-b:v:%d", i), p.VideoBitrate,
			fmt.Sprintf("-maxrate:v:%d", i), p.MaxRate,
			fmt.Sprintf("-bufsize:v:%d", i), p.BufSize,
		)
		streamMaps = append(streamMaps, fmt.Sprintf("v:%d,a:%d,name:%s", i, i, p.Name))
	}

	// HLS packaging flags (automatically generates master.m3u8 + per-variant playlists/segments)
	args = append(args,
		"-var_stream_map", strings.Join(streamMaps, " "),
		"-hls_list_size", "0",
		"-threads", "0",
		"-f", "hls",
		"-hls_playlist_type", "vod",
		"-hls_time", "5",
		"-hls_flags", "independent_segments",
		"-hls_segment_filename", filepath.Join(outputDir, "segment-%v-%03d.ts"),
		"-master_pl_name", "master.m3u8",
		filepath.Join(outputDir, "playlist-%v.m3u8"),
	)

	return args
}

func TranscodeHLS(ctx context.Context, inputPath string, outputDir string, metadata *VideoMetadata) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	profiles := getProfilesForVideo(metadata.Height)
	encoder := detectVideoEncoder()
	args := buildHLSArgs(profiles, inputPath, outputDir, encoder)

	slog.Info("Starting HLS transcode", "input", inputPath, "encoder", encoder, "profiles", len(profiles))

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg transcode failed: %w (output: %s)", err, string(out))
	}

	slog.Info("Completed HLS transcode", "output_dir", outputDir)
	return nil
}
