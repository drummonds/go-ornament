package examples

import ornament "git.bytestone.uk/hum3/go-ornament"

// Initial is the letter B in its vine: two masks, one for each ink.
func Initial() (ink, second []byte) {
	ink, second, ok := ornament.Initial('B', 7)
	if !ok {
		panic("the face has no outline for the letter")
	}
	return ink, second
}
