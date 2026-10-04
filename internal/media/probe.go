package media

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

type VideoMetadata struct {
	Duration  float32
	Width     int
	Height    int
	MediaType string
}

type ffprobeOutput struct {
	Frames []struct {
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		MediaType string `json:"media_type"`
	} `json:"frames"`
	Format struct {
		Duration string `json:"duration"`
	}
}

func Probe(ctx context.Context, inputPath string) (*VideoMetadata, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-show_format",
		"-show_frames",
		"-of", "json",
		inputPath,
	)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var data ffprobeOutput

	if err := json.Unmarshal(output, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal ffprobe output: %v", err)
	}

	var width, height int
	for _, s := range data.Frames {
		if s.MediaType == "video" {
			width = s.Width
			height = s.Height
		}
	}

	if width == 0 || height == 0 {
		return nil, fmt.Errorf("no valid video stream found in %s", inputPath)
	}

	duration, err := strconv.ParseFloat(data.Format.Duration, 64)

	if err != nil {
		return nil, fmt.Errorf("failed to parse duration: %v", err)
	}

	return &VideoMetadata{
		Duration: float32(duration),
		Width:    width,
		Height:   height,
	}, nil
}
