package media

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"meetrec/internal/proc"
)

type stream struct {
	Index      int               `json:"index"`
	CodecType  string            `json:"codec_type"`
	CodecName  string            `json:"codec_name"`
	Channels   int               `json:"channels"`
	SampleRate string            `json:"sample_rate"`
	Duration   string            `json:"duration"`
	StartTime  string            `json:"start_time"`
	Tags       map[string]string `json:"tags"`
}

type probeDoc struct {
	Streams []stream `json:"streams"`
}

type trackInfo struct {
	Name        string `json:"name"`
	StreamIndex int    `json:"stream_index"`
	AudioIndex  int    `json:"audio_index"`
	CodecName   string `json:"codec_name"`
	Channels    int    `json:"channels"`
	SampleRate  string `json:"sample_rate"`
	Duration    string `json:"duration"`
	StartTime   string `json:"start_time"`
	Wav         string `json:"wav"`
}

type manifest struct {
	Source       string               `json:"source"`
	SourceCopied bool                 `json:"source_copied"`
	Mode         string               `json:"mode"`
	Tracks       map[string]trackInfo `json:"tracks"`
}

// Extract writes tracks.json and the WAV files for either the Microphone and
// Desktop pair or the single audio stream.
func Extract(ctx context.Context, source, dest string) error {
	audios, err := audioStreams(ctx, source)
	if err != nil {
		return err
	}
	mode, chosen, err := chooseTracks(audios)
	if err != nil {
		return err
	}
	written := map[string]trackInfo{}
	for _, key := range chosenKeys(mode) {
		info := chosen[key]
		wav := filepath.Join(dest, wavName(key))
		if err := extractWav(ctx, source, info.StreamIndex, wav); err != nil {
			return err
		}
		info.Wav = wav
		written[key] = info
	}
	body, err := json.MarshalIndent(manifest{
		Source:       source,
		SourceCopied: false,
		Mode:         mode,
		Tracks:       written,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "tracks.json"), append(body, '\n'), 0o644)
}

func chosenKeys(mode string) []string {
	if mode == "single" {
		return []string{"Single"}
	}
	return []string{"Microphone", "Desktop"}
}

func wavName(key string) string {
	switch key {
	case "Microphone":
		return "microphone.wav"
	case "Desktop":
		return "desktop.wav"
	default:
		return "single.wav"
	}
}

func chooseTracks(audios []trackInfo) (string, map[string]trackInfo, error) {
	var mic, desk *trackInfo
	for i := range audios {
		switch audios[i].Name {
		case "Microphone":
			mic = &audios[i]
		case "Desktop":
			desk = &audios[i]
		}
	}
	if mic != nil && desk != nil {
		return "split", map[string]trackInfo{"Microphone": *mic, "Desktop": *desk}, nil
	}
	if len(audios) == 1 {
		return "single", map[string]trackInfo{"Single": audios[0]}, nil
	}
	return "", nil, fmt.Errorf("%s", describeAudio(audios))
}

func describeAudio(audios []trackInfo) string {
	if len(audios) == 0 {
		return "аудиодорожек нет"
	}
	parts := make([]string, 0, len(audios))
	for _, audio := range audios {
		name := audio.Name
		if name == "" {
			name = "без имени"
		}
		parts = append(parts, fmt.Sprintf("%d:%s", audio.StreamIndex, name))
	}
	return "аудиодорожки: " + strings.Join(parts, ", ")
}

func audioStreams(ctx context.Context, source string) ([]trackInfo, error) {
	cmd := proc.Command(ctx, "ffprobe",
		"-hide_banner", "-loglevel", "error",
		"-show_streams",
		"-of", "json", source,
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", err)
	}
	var doc probeDoc
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, fmt.Errorf("ffprobe json: %w", err)
	}
	found := make([]trackInfo, 0)
	audioIndex := 0
	for _, stream := range doc.Streams {
		if stream.CodecType != "audio" {
			continue
		}
		start := stream.StartTime
		if start == "" {
			start = "0"
		}
		found = append(found, trackInfo{
			Name:        streamName(stream.Tags),
			StreamIndex: stream.Index,
			AudioIndex:  audioIndex,
			CodecName:   stream.CodecName,
			Channels:    stream.Channels,
			SampleRate:  stream.SampleRate,
			Duration:    stream.Duration,
			StartTime:   start,
		})
		audioIndex++
	}
	return found, nil
}

func streamName(tags map[string]string) string {
	for key, value := range tags {
		if strings.EqualFold(key, "name") && value != "" {
			return value
		}
	}
	return ""
}

func extractWav(ctx context.Context, source string, streamIndex int, dest string) error {
	cmd := proc.Command(ctx, "ffmpeg",
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", source,
		"-map", "0:"+strconv.Itoa(streamIndex),
		"-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le",
		dest,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return nil
}

// LookPath exposes the ffmpeg tools so doctor can report them.
func LookPath(name string) (string, error) {
	return exec.LookPath(name)
}
