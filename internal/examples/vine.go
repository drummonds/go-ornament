package examples

import ornament "git.bytestone.uk/hum3/go-ornament"

// Vine is a layout of the caller's own: a band 16 × 5 cm, one stem along
// it and a motif at each point chosen. Positions are in cm, y up, and
// angles in degrees, 90 being up.
func Vine() []byte {
	return ornament.Grow(ornament.Vine{
		Width:  16,
		Height: 5,
		Stems: []ornament.Stem{{
			Pts: []ornament.Pt{{X: 0.8, Y: 2.5}, {X: 4, Y: 3.2}, {X: 8, Y: 1.8}, {X: 12, Y: 3.2}, {X: 14.4, Y: 2.5}},
			W0:  0.09,
			W1:  0.04,
		}},
		Motifs: []ornament.Motif{
			{Kind: "leaf", X: 2.4, Y: 2.9, Angle: 130, Size: 1.3},
			{Kind: "bud", X: 4, Y: 3.2, Angle: 80, Size: 0.8},
			{Kind: "leaf", X: 6, Y: 2.6, Angle: 250, Size: 1.3},
			{Kind: "flower", X: 8, Y: 1.8, Angle: 90, Size: 1.4},
			{Kind: "leaf", X: 10, Y: 2.4, Angle: 290, Size: 1.3},
			{Kind: "blossoms", X: 12, Y: 3.2, Angle: 80, Size: 0.8},
			{Kind: "lily", X: 14.4, Y: 2.5, Angle: 0, Size: 1},
		},
	}, 42)
}
