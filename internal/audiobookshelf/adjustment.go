package audiobookshelf

// Imported session revisions retain the offset of their original mapping.
const edge = 0.125

// Fade out the shift at both ends. Keeping edge > 0.10 makes the
// mapping strictly increasing, including the first and last seconds.
func weight(f float64) float64 {
	return min(1, f/edge, (1-f)/edge)
}

func (m Mapping) audioFraction(f float64) float64 {
	return f + m.Offset*weight(f)
}

func (m Mapping) bookFraction(f float64) float64 {
	switch {
	case f < edge+m.Offset:
		return lerp(f, 0, edge+m.Offset, 0, edge)
	case f > 1-edge+m.Offset:
		return lerp(f, 1-edge+m.Offset, 1, 1-edge, 1)
	default:
		return f - m.Offset
	}
}
