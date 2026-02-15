package decode

import "image/color"

func getRgb8(col color.Color) (uint8, uint8, uint8) {
	// Alpha is redundant for black and white comparison
	r, g, b, _ := col.RGBA()

	// Convert from 16 bit range to 8 bit range. It is 16 bits even though stored in uint32.
	var remap uint32 = 65535 / 255

	// Convert to 8-bit values (0-255)
	r8 := uint8(r / remap)
	g8 := uint8(g / remap)
	b8 := uint8(b / remap)

	return r8, g8, b8
}
