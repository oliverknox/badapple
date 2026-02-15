package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/oliverknox/badapple/internal/decode"
	"github.com/oliverknox/badapple/internal/fs"
	"github.com/oliverknox/badapple/internal/render"
	"github.com/spf13/cobra"
)

var videoPath = "assets/bad-apple.webm"
var framePathFormat = "tmp/frames/frame_%04d.png"

var decodeVideo bool
var fps int

var rootCmd = &cobra.Command{
	Use:   "badapple",
	Short: "Play Bad Apple in your terminal",
	Long:  "Decodes a video of Bad Apple into frames and render each frame as ASCII in a terminal",
	Run:   run,
}

func run(cmd *cobra.Command, args []string) {
	// Create frames directory if it doesn't exist
	framesDir := filepath.Dir(framePathFormat)
	if err := os.MkdirAll(framesDir, 0700); err != nil {
		log.Fatal(err)
	}

	if decodeVideo == true {
		options := decode.DecodeOptions{
			Input:        videoPath,
			Fps:          fps,
			ScaledWidth:  100,
			ScaledHeight: -1,
			Output:       framePathFormat,
		}

		err := decode.DecodeVideo(options)
		if err != nil {
			log.Fatal("[ERROR]: ", err)
		}
	}

	if fs.CountFiles(framesDir, ".png") < 1 {
		log.Fatal("[ERROR]: No files in frames directory. Enable video decoding to generate frames.")
	}

	frameData, err := decode.DecodeFrames(framePathFormat)
	if err != nil {
		log.Fatal("[ERROR]: ", err)
	}

	if err := render.Render(frameData.Frames, frameData.Width, frameData.Height, fps); err != nil {
		log.Fatal("[ERROR]: ", err)
	}
}

func init() {
	rootCmd.Flags().IntVar(&fps, "fps", 60, "Frames per second")
	rootCmd.Flags().BoolVar(&decodeVideo, "dv", false, "Enable decoding video")
}

func main() {
	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		log.Fatal("[ERROR]: ", err)
	}
}
