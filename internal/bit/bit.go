package bit

type BitMatrixPosition struct {
	// The position of bit in matrix when flattened
	LinearIndex int
	// The position of item containing bit in the matrix
	ArrayIndex int
	// The position of bit in the matrix item
	BitIndex int
}

// Get positional information about a bit in a matrix by its coordinates
func CalcBitMatrixPosition(x int, y int, width int) BitMatrixPosition {
	// Flatten pixels into a linear layout going left to right, top to bottom
	linearIndex := y*width + x
	// Each uint64 holds 64 pixels so shift by that amount to find array index
	arrayIndex := linearIndex / 64
	// Each uint64 holds 64 pixels so find position of the bit by getting the offset
	bitIndex := linearIndex % 64

	return BitMatrixPosition{
		LinearIndex: linearIndex,
		ArrayIndex:  arrayIndex,
		BitIndex:    bitIndex,
	}
}

// Find a bit at given coordinates in pixels array
func FindBit(pixels []uint64, x int, y int, width int) uint64 {
	pos := CalcBitMatrixPosition(x, y, width)
	bit := (pixels[pos.ArrayIndex] >> pos.BitIndex) & 1

	return bit
}
