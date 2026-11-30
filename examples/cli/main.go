package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	livephoto "github.com/sherotree/livephoto-to-gif-go"
)

func main() {
	input := flag.String("input", "", "Input Live Photo video (.mov/.mp4/.m4v) or .livp (required)")
	output := flag.String("output", "", "Output GIF file path (required)")
	fps := flag.Int("fps", 15, "Output frame rate")
	width := flag.Int("width", 480, "Max output width in pixels")
	loop := flag.Int("loop", 0, "Loop count (0 = infinite)")
	check := flag.Bool("check", false, "Check if file looks like a Live Photo video and exit")

	flag.Parse()

	if *input == "" {
		fmt.Println("Usage: cli -input <file.mov> -output <file.gif> [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if *check {
		if livephoto.IsLivePhotoVideo(*input) {
			fmt.Printf("%s looks like a Live Photo video or .livp container\n", *input)
		} else {
			fmt.Printf("%s does not look like a Live Photo video\n", *input)
		}
		return
	}

	if *output == "" {
		log.Fatal("Output file required (use -output)")
	}

	fmt.Printf("Converting %s → %s...\n", *input, *output)

	err := livephoto.ConvertToFile(*input, *output, livephoto.Options{
		FPS:   *fps,
		Width: *width,
		Loop:  *loop,
	})
	if err != nil {
		log.Fatalf("Conversion failed: %v", err)
	}

	info, err := os.Stat(*output)
	if err != nil {
		log.Fatalf("Could not stat output: %v", err)
	}
	fmt.Printf("Done! Output: %s (%.2f KB)\n", *output, float64(info.Size())/1024)
}
