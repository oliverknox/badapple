package decode

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

type DecodeOptions struct {
	Input        string
	Fps          int
	ScaledHeight int
	ScaledWidth  int
	Output       string
}

// Decode a video file and export each frame
func DecodeVideo(options DecodeOptions) error {
	// Resize video preserving aspect ration and output every frame
	cmd := exec.Command(
		"ffmpeg",
		"-i", options.Input,
		"-r", strconv.Itoa(options.Fps),
		"-vf", fmt.Sprintf("scale=%d:%d", options.ScaledWidth, options.ScaledHeight),
		options.Output,
	)

	// Write ffmpeg stdout/stderr to console
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}
