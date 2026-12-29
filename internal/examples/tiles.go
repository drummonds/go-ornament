package examples

import ornament "git.bytestone.uk/hum3/go-ornament"

// Tiles are four tiles of one set: the corners are the same on each, and
// the seed grows the centre.
func Tiles() [][]byte {
	var tiles [][]byte
	for _, seed := range []uint32{1, 2, 3, 5} {
		tiles = append(tiles, ornament.Tile(seed))
	}
	return tiles
}
