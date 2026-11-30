package livephoto

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image/gif"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// createTestVideo generates a minimal test video with FFmpeg's testsrc.
func createTestVideo(t *testing.T, path string, duration float64) {
	t.Helper()

	if exec.Command("ffmpeg", "-version").Run() != nil {
		t.Skip("FFmpeg not available, skipping video generation test")
	}

	cmd := exec.Command(
		"ffmpeg",
		"-f", "lavfi",
		"-i", fmt.Sprintf("testsrc=duration=%.1f:size=320x240:rate=10", duration),
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-y",
		"-loglevel", "error",
		path,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to create test video: %v\nStderr: %s", err, stderr.String())
	}
}

// createTestLIVP builds a minimal ZIP .livp containing a short video.
func createTestLIVP(t *testing.T, livpPath, videoName string) {
	t.Helper()

	dir := t.TempDir()
	videoPath := filepath.Join(dir, videoName)
	createTestVideo(t, videoPath, 0.5)

	videoData, err := os.ReadFile(videoPath)
	if err != nil {
		t.Fatalf("read video: %v", err)
	}

	f, err := os.Create(livpPath)
	if err != nil {
		t.Fatalf("create livp: %v", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	w, err := zw.Create(videoName)
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(videoData); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	// Add a dummy still image name often seen in .livp containers.
	iw, err := zw.Create("IMG_0001.JPG")
	if err != nil {
		t.Fatalf("zip create image: %v", err)
	}
	if _, err := iw.Write([]byte("fake-jpeg")); err != nil {
		t.Fatalf("zip write image: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
}

func requireFFmpeg(t *testing.T) {
	t.Helper()
	if err := checkFFmpeg(); err != nil {
		t.Skip("FFmpeg not installed:", err)
	}
}

func assertValidGIF(t *testing.T, data []byte) *gif.GIF {
	t.Helper()
	if len(data) == 0 {
		t.Fatal("empty GIF data")
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("not a valid GIF: %v", err)
	}
	if len(g.Image) == 0 {
		t.Fatal("GIF has no frames")
	}
	return g
}

func TestCheckFFmpeg(t *testing.T) {
	requireFFmpeg(t)
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	if opts.FPS != 15 {
		t.Errorf("FPS = %d, want 15", opts.FPS)
	}
	if opts.Width != 480 {
		t.Errorf("Width = %d, want 480", opts.Width)
	}
	if opts.Loop != 0 {
		t.Errorf("Loop = %d, want 0", opts.Loop)
	}
}

func TestIsLivePhotoVideo(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"video.mov", true},
		{"video.MOV", true},
		{"video.mp4", true},
		{"video.MP4", true},
		{"video.m4v", true},
		{"photo.livp", true},
		{"photo.LIVP", true},
		{"image.jpg", false},
		{"image.png", false},
		{"file.txt", false},
		{"", false},
	}

	for _, tt := range tests {
		got := IsLivePhotoVideo(tt.path)
		if got != tt.want {
			t.Errorf("IsLivePhotoVideo(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestConvert(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	videoPath := filepath.Join(dir, "test.mp4")
	createTestVideo(t, videoPath, 1.0)

	data, err := Convert(videoPath, Options{FPS: 10, Width: 200, Loop: 0})
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}
	assertValidGIF(t, data)
}

func TestConvertToFile(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	videoPath := filepath.Join(dir, "test.mov")
	outputPath := filepath.Join(dir, "output.gif")
	createTestVideo(t, videoPath, 0.5)

	if err := ConvertToFile(videoPath, outputPath, DefaultOptions()); err != nil {
		t.Fatalf("ConvertToFile failed: %v", err)
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("output file not created: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("output file is empty")
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	assertValidGIF(t, data)
}

func TestConvertBytes(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	videoPath := filepath.Join(dir, "test.mp4")
	createTestVideo(t, videoPath, 0.5)

	videoData, err := os.ReadFile(videoPath)
	if err != nil {
		t.Fatalf("read test video: %v", err)
	}

	gifData, err := ConvertBytes(videoData, Options{FPS: 10, Width: 150, Loop: 0})
	if err != nil {
		t.Fatalf("ConvertBytes failed: %v", err)
	}
	assertValidGIF(t, gifData)
}

func TestConvertBytesEmpty(t *testing.T) {
	requireFFmpeg(t)

	_, err := ConvertBytes(nil, DefaultOptions())
	if err == nil {
		t.Error("expected error for empty video data")
	}
}

func TestConvertLIVP(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	livpPath := filepath.Join(dir, "photo.livp")
	createTestLIVP(t, livpPath, "IMG_0001.mp4")

	data, err := Convert(livpPath, DefaultOptions())
	if err != nil {
		t.Fatalf("Convert .livp failed: %v", err)
	}
	assertValidGIF(t, data)
}

func TestConvertLIVPNoVideo(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	livpPath := filepath.Join(dir, "empty.livp")

	f, err := os.Create(livpPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("still.jpg")
	_, _ = w.Write([]byte("not-a-video"))
	_ = zw.Close()
	_ = f.Close()

	_, err = Convert(livpPath, DefaultOptions())
	if err == nil {
		t.Error("expected error for .livp without video")
	}
}

func TestConvertInvalidFile(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	invalidPath := filepath.Join(dir, "invalid.txt")
	if err := os.WriteFile(invalidPath, []byte("not a video"), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	_, err := Convert(invalidPath, DefaultOptions())
	if err == nil {
		t.Error("expected error for invalid file")
	}
}

func TestConvertNonexistentFile(t *testing.T) {
	requireFFmpeg(t)

	_, err := Convert("/nonexistent/file.mp4", DefaultOptions())
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestConvertWithCustomOptions(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	videoPath := filepath.Join(dir, "test.mp4")
	createTestVideo(t, videoPath, 0.5)

	tests := []struct {
		name string
		opts Options
	}{
		{name: "HighFPS", opts: Options{FPS: 30, Width: 320, Loop: 0}},
		{name: "SmallWidth", opts: Options{FPS: 15, Width: 100, Loop: 0}},
		{name: "LimitedLoop", opts: Options{FPS: 10, Width: 200, Loop: 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Convert(videoPath, tt.opts)
			if err != nil {
				t.Fatalf("Convert failed: %v", err)
			}
			assertValidGIF(t, data)
		})
	}
}

func TestConvertZeroOptions(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	videoPath := filepath.Join(dir, "test.mp4")
	createTestVideo(t, videoPath, 0.5)

	data, err := Convert(videoPath, Options{})
	if err != nil {
		t.Fatalf("Convert with zero options failed: %v", err)
	}
	assertValidGIF(t, data)
}

func TestConvertCorruptVideo(t *testing.T) {
	requireFFmpeg(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.mp4")
	if err := os.WriteFile(path, []byte("this is not a video"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Convert(path, DefaultOptions())
	if err == nil {
		t.Error("expected error for corrupt video")
	}
}
