// Package qr encodes bytes as a QR code, model 2, following ISO/IEC 18004.
package qr

import "errors"

// Level is the error correction level.
type Level int

// Levels, from the least to the most redundant.
const (
	Low Level = iota
	Medium
	Quartile
	High
)

// formatBits are the two bits that name each level in the code.
var formatBits = [4]int{1, 0, 3, 2}

// eccPerBlock and blocks are the number of error correction codewords in each
// block and the number of blocks, by level and version.
var eccPerBlock = [4][41]int{
	{0, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},
	{0, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
}

var blocks = [4][41]int{
	{0, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},
	{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},
	{0, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},
	{0, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},
}

// Code is a square of dark and light modules.
type Code struct {
	Size    int
	modules []bool
	// fixed marks the patterns, which hold no data and are not masked.
	fixed []bool
}

// Dark reports whether the module at column x and row y is dark.
func (c *Code) Dark(x, y int) bool { return c.modules[y*c.Size+x] }

// rawModules is how many modules of a version hold codewords.
func rawModules(version int) int {
	n := (16*version+128)*version + 64
	if version >= 2 {
		align := version/7 + 2
		n -= (25*align-10)*align - 55
		if version >= 7 {
			n -= 36
		}
	}
	return n
}

func dataCodewords(version int, level Level) int {
	return rawModules(version)/8 - eccPerBlock[level][version]*blocks[level][version]
}

// countBits is the size of the length of a byte segment.
func countBits(version int) int {
	if version < 10 {
		return 8
	}
	return 16
}

// Encode returns the smallest code that holds data at the given level.
func Encode(data []byte, level Level) (*Code, error) {
	if level < Low || level > High {
		return nil, errors.New("qr: unknown level")
	}
	version := 1
	for ; version <= 40; version++ {
		if 4+countBits(version)+8*len(data) <= 8*dataCodewords(version, level) {
			break
		}
	}
	if version > 40 {
		return nil, errors.New("qr: too much data for a code")
	}
	return draw(version, level, codewords(data, version, level)), nil
}

// codewords packs data, pads it, adds error correction and interleaves the
// blocks.
func codewords(data []byte, version int, level Level) []byte {
	capacity := dataCodewords(version, level)
	packed := make([]byte, 0, capacity)
	length := 0
	add := func(value, bits int) {
		for i := bits - 1; i >= 0; i-- {
			if length%8 == 0 {
				packed = append(packed, 0)
			}
			packed[length/8] |= byte(value>>i&1) << (7 - length%8)
			length++
		}
	}
	add(0b0100, 4) // Byte mode.
	add(len(data), countBits(version))
	for _, b := range data {
		add(int(b), 8)
	}
	add(0, min(4, 8*capacity-length))
	for pad := byte(0xEC); len(packed) < capacity; pad ^= 0xEC ^ 0x11 {
		packed = append(packed, pad)
	}

	count, eccLen := blocks[level][version], eccPerBlock[level][version]
	total := rawModules(version) / 8
	// Blocks differ by at most one codeword, the longer ones last.
	short := count - total%count
	shortData := total/count - eccLen
	generator := divisor(eccLen)
	var parts, eccs [][]byte
	for i, at := 0, 0; i < count; i++ {
		size := shortData
		if i >= short {
			size++
		}
		parts = append(parts, packed[at:at+size])
		eccs = append(eccs, remainder(packed[at:at+size], generator))
		at += size
	}
	out := make([]byte, 0, total)
	for i := range shortData + 1 {
		for _, part := range parts {
			if i < len(part) {
				out = append(out, part[i])
			}
		}
	}
	for i := range eccLen {
		for _, ecc := range eccs {
			out = append(out, ecc[i])
		}
	}
	return out
}

// multiply is the product in GF(2^8) with the polynomial of QR codes.
func multiply(a, b byte) byte {
	product := 0
	for i := 7; i >= 0; i-- {
		product = product<<1 ^ (product>>7)*0x11D
		product ^= int(b>>i&1) * int(a)
	}
	return byte(product)
}

// divisor is the Reed-Solomon generator polynomial of a degree, without its
// leading 1.
func divisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1
	root := byte(1)
	for range degree {
		for j := range result {
			result[j] = multiply(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = multiply(root, 2)
	}
	return result
}

func remainder(data, generator []byte) []byte {
	result := make([]byte, len(generator))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i, g := range generator {
			result[i] ^= multiply(g, factor)
		}
	}
	return result
}

// set paints a module of a pattern.
func (c *Code) set(x, y int, dark bool) {
	c.modules[y*c.Size+x] = dark
	c.fixed[y*c.Size+x] = true
}

// square paints the concentric rings of a finder or alignment pattern, dark
// where light does not say otherwise, clipped to the code.
func (c *Code) square(x, y, radius int, light func(ring int) bool) {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if px, py := x+dx, y+dy; px >= 0 && px < c.Size && py >= 0 && py < c.Size {
				c.set(px, py, !light(max(dx, -dx, dy, -dy)))
			}
		}
	}
}

func alignmentPositions(version, size int) []int {
	if version == 1 {
		return nil
	}
	count := version/7 + 2
	step := (version*8 + count*3 + 5) / (count*4 - 4) * 2
	positions := make([]int, count)
	positions[0] = 6
	for i, at := count-1, size-7; i > 0; i, at = i-1, at-step {
		positions[i] = at
	}
	return positions
}

func draw(version int, level Level, data []byte) *Code {
	size := version*4 + 17
	c := &Code{Size: size, modules: make([]bool, size*size), fixed: make([]bool, size*size)}

	for i := range size {
		c.set(6, i, i%2 == 0)
		c.set(i, 6, i%2 == 0)
	}
	// Finder patterns and their light separators.
	for _, corner := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		c.square(corner[0], corner[1], 4, func(ring int) bool { return ring == 2 || ring == 4 })
	}
	positions := alignmentPositions(version, size)
	last := len(positions) - 1
	for i, x := range positions {
		for j, y := range positions {
			// Not over the finder patterns.
			if (i == 0 && j == 0) || (i == 0 && j == last) || (i == last && j == 0) {
				continue
			}
			c.square(x, y, 2, func(ring int) bool { return ring == 1 })
		}
	}
	c.drawFormat(level, 0) // Reserves its place.
	if version >= 7 {
		rem := version
		for range 12 {
			rem = rem<<1 ^ (rem>>11)*0x1F25
		}
		bits := version<<12 | rem
		for i := range 18 {
			dark := bits>>i&1 != 0
			a, b := size-11+i%3, i/3
			c.set(a, b, dark)
			c.set(b, a, dark)
		}
	}

	// Data goes in pairs of columns, from the right, snaking up and down.
	bit := 0
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for step := range size {
			for j := range 2 {
				x := right - j
				y := step
				if (right+1)&2 == 0 {
					y = size - 1 - step
				}
				if !c.fixed[y*size+x] && bit < len(data)*8 {
					c.modules[y*size+x] = data[bit/8]>>(7-bit%8)&1 != 0
					bit++
				}
			}
		}
	}

	best, lowest := 0, -1
	for mask := range 8 {
		c.mask(mask)
		c.drawFormat(level, mask)
		if score := c.penalty(); lowest < 0 || score < lowest {
			best, lowest = mask, score
		}
		c.mask(mask) // Undoes it.
	}
	c.mask(best)
	c.drawFormat(level, best)
	return c
}

// drawFormat writes the level and mask, twice, with their error correction.
func (c *Code) drawFormat(level Level, mask int) {
	data := formatBits[level]<<3 | mask
	rem := data
	for range 10 {
		rem = rem<<1 ^ (rem>>9)*0x537
	}
	bits := (data<<10 | rem) ^ 0x5412
	dark := func(i int) bool { return bits>>i&1 != 0 }

	for i := range 6 {
		c.set(8, i, dark(i))
	}
	c.set(8, 7, dark(6))
	c.set(8, 8, dark(7))
	c.set(7, 8, dark(8))
	for i := 9; i < 15; i++ {
		c.set(14-i, 8, dark(i))
	}
	for i := range 8 {
		c.set(c.Size-1-i, 8, dark(i))
	}
	for i := 8; i < 15; i++ {
		c.set(8, c.Size-15+i, dark(i))
	}
	c.set(8, c.Size-8, true) // Always dark.
}

var masks = [8]func(x, y int) bool{
	func(x, y int) bool { return (x+y)%2 == 0 },
	func(_, y int) bool { return y%2 == 0 },
	func(x, _ int) bool { return x%3 == 0 },
	func(x, y int) bool { return (x+y)%3 == 0 },
	func(x, y int) bool { return (x/3+y/2)%2 == 0 },
	func(x, y int) bool { return x*y%2+x*y%3 == 0 },
	func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 },
	func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 },
}

// mask inverts the data modules that the pattern selects.
func (c *Code) mask(pattern int) {
	for y := range c.Size {
		for x := range c.Size {
			if i := y*c.Size + x; !c.fixed[i] && masks[pattern](x, y) {
				c.modules[i] = !c.modules[i]
			}
		}
	}
}

// penalty rates how hard the code is to read; the mask with the lowest wins.
func (c *Code) penalty() int {
	score, dark := 0, 0
	// A finder pattern with four light modules on one side.
	finders := [2]int{0b10111010000, 0b00001011101}
	for _, vertical := range []bool{false, true} {
		for line := range c.Size {
			run, last, window := 0, false, 0
			for i := range c.Size {
				var module bool
				if vertical {
					module = c.Dark(line, i)
				} else {
					module = c.Dark(i, line)
				}
				if i > 0 && module == last {
					run++
				} else {
					run = 1
				}
				last = module
				switch {
				case run == 5:
					score += 3
				case run > 5:
					score++
				}
				window = window << 1 & 0x7FF
				if module {
					window |= 1
				}
				if i >= 10 && (window == finders[0] || window == finders[1]) {
					score += 40
				}
			}
		}
	}
	for y := range c.Size {
		for x := range c.Size {
			if c.Dark(x, y) {
				dark++
			}
			if x+1 < c.Size && y+1 < c.Size &&
				c.Dark(x, y) == c.Dark(x+1, y) && c.Dark(x, y) == c.Dark(x, y+1) && c.Dark(x, y) == c.Dark(x+1, y+1) {
				score += 3
			}
		}
	}
	total := c.Size * c.Size
	// Ten points for each 5% away from half dark.
	score += (max(dark*20-total*10, total*10-dark*20)+total-1)/total*10 - 10
	return score
}
