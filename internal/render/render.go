package render

import (
	"bufio"
	"os"
	"strings"
	"time"

	"github.com/oliverknox/badapple/internal/bit"
)

// Creates a frame buffer, remapped to target dimensions, assuming an ON bit represents white and an OFF bit represents black
func createFrameBuffer(pixels []uint64, width int, height int, targetWidth int, targetHeight int) []byte {
	reset := "\033[0m"
	gray := "\033[37m"

	// Calculate mapping between matrix dimensions and target dimensions
	xRatio := float64(width) / float64(targetWidth)
	yRatio := float64(height) / float64(targetHeight)

	var matrix strings.Builder
	for y := 0; y < targetHeight; y++ {
		// Map target Y to nearest matrix value
		srcY := int(float64(y) * yRatio)

		for x := 0; x < targetWidth; x++ {
			// Map target X to nearest matrix value
			srcX := int(float64(x) * xRatio)

			bit := bit.FindBit(pixels, srcX, srcY, width)

			if bit == 1 {
				// White pixel
				matrix.WriteString("@")
			} else {
				// Black pixel
				matrix.WriteString(gray + "+" + reset)
			}
		}
		matrix.WriteString("\n")
	}

	return []byte(matrix.String())
}

// Render all frames at specified fps
func Render(frames [][]uint64, width int, height int, fps int) error {
	frameDelay := time.Second / time.Duration(fps)
	writer := bufio.NewWriter(os.Stdout)

	for _, frame := range frames {
		buffer := createFrameBuffer(frame, width, height, int(float64(width)*2.3), height)
		_, err := writer.Write(buffer)

		if err != nil {
			return err
		}

		// Make sure to flush, or nothing may appear
		writer.Flush()
		time.Sleep(frameDelay)
	}

	return nil
}
