package examples

import ornament "git.bytestone.uk/hum3/go-ornament"

// Margin is the authored margin, grown from a seed.
func Margin() []byte {
	return ornament.Margin(20261228)
}
