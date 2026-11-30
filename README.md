# livephoto-to-gif-go

Idiomatic Go library to convert Apple Live Photo videos into animated GIFs, all offline.

[**Live Photo to GIF**](https://www.uwarp.design/livephoto-to-gif)

Module path: [`github.com/sherotree/livephoto-to-gif-go`](https://pkg.go.dev/github.com/sherotree/livephoto-to-gif-go) (indexed by the Go module proxy after the first tagged release — see [Publishing](#publishing-pkggodev)).

## System requirements

**FFmpeg must be installed** and available on `PATH`. This library shells out to the system `ffmpeg` binary; it does not embed FFmpeg.

```bash
# macOS
brew install ffmpeg

# Ubuntu/Debian
sudo apt install ffmpeg

# Fedora/RHEL
sudo dnf install ffmpeg

# Windows
# Download from https://ffmpeg.org/download.html and add ffmpeg to PATH
```

If FFmpeg is missing, conversion returns a clear error with install hints. No other system libraries (e.g. libheif) are required for `.mov` / `.mp4` / `.m4v` / ZIP-based `.livp` inputs.

## Install (after the first tagged release)

```bash
go get github.com/sherotree/livephoto-to-gif-go@latest
```

Until a semver tag is published, clone this repo and import the module path locally (Go workspace / `replace`, or just `go test` / `go run` inside the checkout).

## Quick start

```go
package main

import (
	"log"

	livephoto "github.com/sherotree/livephoto-to-gif-go"
)

func main() {
	// Convert with default options (15 fps, 480px width, infinite loop)
	err := livephoto.ConvertToFile(
		"IMG_1234.mov",
		"output.gif",
		livephoto.DefaultOptions(),
	)
	if err != nil {
		log.Fatal(err)
	}
}
```

## API

### Conversion

| Function | Description |
| --- | --- |
| `Convert(inputPath string, opts Options) ([]byte, error)` | Convert a video / `.livp` file to GIF bytes |
| `ConvertToFile(inputPath, outputPath string, opts Options) error` | Convert and write a GIF to disk |
| `ConvertBytes(videoData []byte, opts Options) ([]byte, error)` | Convert video bytes to GIF bytes |

### Options

| Function | Description |
| --- | --- |
| `DefaultOptions() Options` | Recommended defaults: 15 fps, 480 px width, infinite loop |

### Utilities

| Function | Description |
| --- | --- |
| `IsLivePhotoVideo(path string) bool` | True for `.mov`, `.mp4`, `.m4v`, or `.livp` extensions |

### Types

```go
type Options struct {
	FPS   int // Output frame rate (default: 15)
	Width int // Max output width in pixels; height scales (default: 480)
	Loop  int // Loop count; 0 = infinite (default: 0)
}
```

## Examples

### Convert from bytes

```go
videoData, _ := os.ReadFile("input.mov")

gifData, err := livephoto.ConvertBytes(videoData, livephoto.DefaultOptions())
if err != nil {
	log.Fatal(err)
}

os.WriteFile("output.gif", gifData, 0644)
```

### Custom options

```go
opts := livephoto.Options{
	FPS:   30,
	Width: 800,
	Loop:  0,
}

data, err := livephoto.Convert("video.mp4", opts)
if err != nil {
	log.Fatal(err)
}

os.WriteFile("high-quality.gif", data, 0644)
```

### Check input extension

```go
if livephoto.IsLivePhotoVideo("IMG_1234.mov") {
	// proceed with conversion
}
```

### CLI example

See [`examples/cli/main.go`](./examples/cli/main.go):

```bash
cd examples/cli
go run . -input video.mov -output output.gif
go run . -input video.mp4 -output output.gif -fps 30 -width 800
go run . -input photo.livp -output output.gif
```

## How it works

1. **Palette generation** — FFmpeg `palettegen` with `stats_mode=diff`
2. **Dithering** — Bayer dithering via `paletteuse`
3. **Scaling** — Lanczos resampling to the configured max width
4. **`.livp`** — When the file is a ZIP container, extract the embedded `.mov`/`.mp4`/`.m4v` first, then convert

Defaults match the [Live Photo to GIF](https://www.uwarp.design/livephoto-to-gif) web tool (15 fps, max width 480, infinite loop).

## Checks

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

Tests generate short fixtures with FFmpeg `testsrc` (and ZIP `.livp` fixtures) and validate GIF output. FFmpeg must be installed to run conversion tests.

## Publishing (pkg.go.dev)

Go does **not** use a separate package-registry upload. Public modules are discovered when:

1. The code lives at the module path URL (`github.com/sherotree/livephoto-to-gif-go`).
2. A **semantic version git tag** (for example `v0.1.0`) is pushed.
3. That version is fetched through **proxy.golang.org**, which caches it and records it on **index.golang.org**.
4. **pkg.go.dev** polls the index and documents the module (usually within a few minutes).

Do **not** retag or rewrite a published version. Coordinate the first tag with the maintainer before releasing.

## Supported formats

- **Input**: `.mov`, `.mp4`, `.m4v`, and ZIP-based `.livp` containers that embed a video
- **Output**: animated GIF (GIF89a) with an optimized 256-color palette

Live Photos pair a still image with a short video. Export the video from Photos (Share → Save to Files), or pass a `.livp` ZIP that already contains the video.

## License

MIT. Author: [Sherotree](https://github.com/sherotree). See [LICENSE](./LICENSE).
