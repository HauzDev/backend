package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// ErrNoFFmpeg: o servidor não tem ffmpeg e ffprobe, necessários para vídeos.
var ErrNoFFmpeg = errors.New("ffmpeg não está instalado")

// Só o que os navegadores tocam.
var (
	videoCodecs = []string{"h264", "vp8", "vp9", "av1"}
	audioCodecs = []string{"aac", "mp3", "opus", "vorbis"}
)

// FFmpegError diz o que falta para aceitar vídeos; nil se está tudo instalado.
func FFmpegError() error {
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(name); err != nil {
			return ErrNoFFmpeg
		}
	}
	return nil
}

// Video aceita MP4 (ou MOV) e WebM. Não recodifica: só copia o primeiro vídeo e o primeiro áudio
// para um arquivo novo, sem os metadados (que podem ter a localização). Sem faixa de áudio, sai
// marcado como animado: é exibido como um GIF.
func Video(ctx context.Context, data []byte) (*Converted, error) {
	if err := FFmpegError(); err != nil {
		return nil, err
	}
	// O formato é decidido aqui: o ffmpeg nunca adivinha (uma playlist o faria ler outros arquivos).
	var demuxer, format string
	switch {
	case len(data) > 12 && string(data[4:8]) == "ftyp":
		demuxer, format = "mov", "mp4"
	case bytes.HasPrefix(data, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		demuxer, format = "matroska", "webm"
	default:
		return nil, ErrInvalidFile
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	dir, err := os.MkdirTemp("", "hauz-video-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out."+format)
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	input := []string{"-v", "error", "-protocol_whitelist", "file", "-f", demuxer}

	raw, err := exec.CommandContext(ctx, "ffprobe", append(slices.Clone(input), "-show_entries", "stream=codec_type,codec_name,width,height", "-of", "json", in)...).Output()
	if err != nil {
		return nil, ErrInvalidFile
	}
	var probe struct {
		Streams []struct {
			Type   string `json:"codec_type"`
			Codec  string `json:"codec_name"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, ErrInvalidFile
	}
	result := &Converted{Format: format}
	var video, audio bool
	for _, s := range probe.Streams {
		switch {
		case s.Type == "video" && !video:
			video, result.Width, result.Height = true, s.Width, s.Height
			if !slices.Contains(videoCodecs, s.Codec) {
				return nil, ErrInvalidFile
			}
		case s.Type == "audio" && !audio:
			audio = true
			if !slices.Contains(audioCodecs, s.Codec) {
				return nil, ErrInvalidFile
			}
		}
	}
	// WebM não leva H.264: um MKV com ele não tocaria.
	if !video || result.Width < 1 {
		return nil, ErrInvalidFile
	}
	args := append(slices.Clone(input), "-i", in, "-map", "0:V:0", "-map", "0:a:0?", "-c", "copy", "-map_metadata", "-1", "-map_chapters", "-1")
	if format == "mp4" {
		args = append(args, "-movflags", "+faststart")
	}
	if message, err := exec.CommandContext(ctx, "ffmpeg", append(args, out)...).CombinedOutput(); err != nil {
		log.Printf("mídia: ffmpeg recusou um vídeo: %s", message)
		return nil, ErrInvalidFile
	}
	file, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	result.Files, result.Animated = map[string][]byte{"full." + format: file}, !audio
	return result, nil
}
