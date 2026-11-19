package media

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

type AudioMetadata struct {
	Index    int
	Language string
	Title    string
}

type VideoMetadata struct {
	Duration  float64
	Width     int
	Height    int
	MediaType string
}

type ffprobeOutput struct {
	Streams []struct {
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		CodecType string `json:"codec_type"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

type ffprobeAudioOutput struct {
	Streams []struct {
		Index int `json:"index"`
		Tags  struct {
			Language string `json:"language"`
			Title    string `json:"title"`
		} `json:"tags"`
	} `json:"streams"`
}

/* Gets video and audio metadata */
func Probe(ctx context.Context, inputPath string) (*VideoMetadata, []AudioMetadata, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-show_entries", "format=duration:stream=width,height,codec_type",
		"-select_streams", "v:0",
		"-of", "json",
		inputPath,
	)
	output, err := cmd.Output()
	if err != nil {
		return nil, nil, err
	}

	var data ffprobeOutput

	if err := json.Unmarshal(output, &data); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal ffprobe output: %v", err)
	}

	if len(data.Streams) == 0 {
		return nil, nil, fmt.Errorf("no video stream found for %s", inputPath)
	}

	stream := data.Streams[0]
	if stream.Width <= 0 || stream.Height <= 0 {
		return nil, nil, fmt.Errorf("invalid video dimensions in %s", inputPath)
	}

	duration, err := strconv.ParseFloat(data.Format.Duration, 64)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse duration: %v", err)
	}

	// Get Audio metadata
	cmd = exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-select_streams", "a",
		"-show_entries", "stream=index:stream_tags=language,title",
		"-of", "json",
		inputPath,
	)

	output, err = cmd.Output()

	if err != nil {
		return nil, nil, fmt.Errorf("failed to probe audio streams: %v", err)
	}

	var audioOutput ffprobeAudioOutput

	if err = json.Unmarshal(output, &audioOutput); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal ffprobe audio output: %v", err)
	}

	var audioMetadata []AudioMetadata
	for _, audioOutput := range audioOutput.Streams {
		audioMetadata = append(audioMetadata, AudioMetadata{
			Index:    audioOutput.Index,
			Title:    audioOutput.Tags.Title,
			Language: audioOutput.Tags.Language,
		})
	}

	return &VideoMetadata{
		Duration:  float64(duration),
		Width:     stream.Width,
		Height:    stream.Height,
		MediaType: stream.CodecType,
	}, audioMetadata, nil
}
