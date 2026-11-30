// Package livephoto converts Apple Live Photo videos into animated GIFs.
//
// System dependency: FFmpeg must be installed and available on PATH.
// If FFmpeg is missing, conversion functions return a clear error.
package livephoto

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

// Options configures GIF conversion parameters.
type Options struct {
	// FPS sets the output frame rate (default: 15).
	FPS int
	// Width sets the max output width in pixels; height scales proportionally (default: 480).
	Width int
	// Loop sets the number of times the GIF should loop; 0 = infinite (default: 0).
	Loop int
}

// DefaultOptions returns the recommended conversion options matching the
// Live Photo to GIF web tool defaults (15 fps, 480 px width, infinite loop).
func DefaultOptions() Options {
	return Options{
		FPS:   15,
		Width: 480,
		Loop:  0,
	}
}

// Convert converts a Live Photo video file to an animated GIF.
// Supported inputs: .mov, .mp4, .m4v, and .livp (ZIP containers that embed a video).
// Returns the GIF file bytes.
//
// System dependency: FFmpeg must be installed and available in PATH.
// Install via: brew install ffmpeg (macOS), apt install ffmpeg (Linux), or from ffmpeg.org.
func Convert(inputPath string, opts Options) ([]byte, error) {
	if err := checkFFmpeg(); err != nil {
		return nil, err
	}

	opts = applyDefaults(opts)

	ext := strings.ToLower(filepath.Ext(inputPath))
	switch {
	case isVideoExt(ext):
		return convertVideo(inputPath, opts)
	case ext == ".livp":
		return convertLIVP(inputPath, opts)
	default:
		return nil, fmt.Errorf("unsupported file: %s (expected .mov, .mp4, .m4v, or .livp)", inputPath)
	}
}

// ConvertToFile converts a Live Photo video to GIF and writes it to outputPath.
func ConvertToFile(inputPath, outputPath string, opts Options) error {
	data, err := Convert(inputPath, opts)
	if err != nil {
		return err
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}
	return nil
}

// ConvertBytes converts a Live Photo video from bytes to GIF bytes.
// A temporary .mp4 file is created for processing.
func ConvertBytes(videoData []byte, opts Options) ([]byte, error) {
	if err := checkFFmpeg(); err != nil {
		return nil, err
	}
	if len(videoData) == 0 {
		return nil, errors.New("empty video data")
	}

	tmp, err := os.CreateTemp("", "livephoto-input-*.mp4")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp input: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(videoData); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("failed to write temp input: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("failed to close temp input: %w", err)
	}

	return convertVideo(tmpPath, applyDefaults(opts))
}

// IsLivePhotoVideo reports whether path looks like a Live Photo video or .livp container
// based on its file extension (.mov, .mp4, .m4v, .livp).
func IsLivePhotoVideo(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return isVideoExt(ext) || ext == ".livp"
}

func applyDefaults(opts Options) Options {
	if opts.FPS == 0 {
		opts.FPS = 15
	}
	if opts.Width == 0 {
		opts.Width = 480
	}
	return opts
}

func isVideoExt(ext string) bool {
	return ext == ".mov" || ext == ".mp4" || ext == ".m4v"
}

func convertVideo(inputPath string, opts Options) ([]byte, error) {
	if _, err := os.Stat(inputPath); err != nil {
		return nil, fmt.Errorf("input file: %w", err)
	}

	outFile, err := os.CreateTemp("", "livephoto-*.gif")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp output: %w", err)
	}
	outputPath := outFile.Name()
	outFile.Close()
	defer os.Remove(outputPath)

	filter := fmt.Sprintf(
		"fps=%d,scale=%d:-1:flags=lanczos,split[s0][s1];[s0]palettegen=stats_mode=diff[p];[s1][p]paletteuse=dither=bayer",
		opts.FPS,
		opts.Width,
	)

	var stderr bytes.Buffer
	err = ffmpeg.Input(inputPath).
		Output(outputPath, ffmpeg.KwArgs{
			"vf":   filter,
			"loop": opts.Loop,
		}).
		OverWriteOutput().
		WithErrorOutput(&stderr).
		Silent(true).
		Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("ffmpeg conversion failed: %w (%s)", err, truncate(msg, 500))
		}
		return nil, fmt.Errorf("ffmpeg conversion failed: %w", err)
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read output: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("ffmpeg produced empty GIF")
	}
	return data, nil
}

// convertLIVP extracts a video from a .livp ZIP container and converts it.
// Huawei/honor .livp files are ZIP archives containing a still image and a short video.
func convertLIVP(inputPath string, opts Options) ([]byte, error) {
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open .livp (expected ZIP container): %w", err)
	}
	defer r.Close()

	var videoEntry *zip.File
	for _, f := range r.File {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if isVideoExt(ext) {
			videoEntry = f
			break
		}
	}
	if videoEntry == nil {
		return nil, errors.New(".livp contains no .mov/.mp4/.m4v video")
	}

	rc, err := videoEntry.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open video inside .livp: %w", err)
	}
	defer rc.Close()

	ext := strings.ToLower(filepath.Ext(videoEntry.Name))
	tmp, err := os.CreateTemp("", "livephoto-livp-*"+ext)
	if err != nil {
		return nil, fmt.Errorf("failed to create temp video: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmp, rc); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("failed to extract video from .livp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("failed to close temp video: %w", err)
	}

	return convertVideo(tmpPath, opts)
}

func checkFFmpeg() error {
	cmd := exec.Command("ffmpeg", "-version")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return errors.New(
			"ffmpeg not found: install FFmpeg (https://ffmpeg.org) or via package manager:\n" +
				"  macOS: brew install ffmpeg\n" +
				"  Ubuntu/Debian: sudo apt install ffmpeg\n" +
				"  Fedora/RHEL: sudo dnf install ffmpeg\n" +
				"  Windows: download from ffmpeg.org/download.html",
		)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
