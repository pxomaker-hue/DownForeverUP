package main

type pageWipe struct {
	reverse          bool
	pixel, diagonal  int
	ink, accent, rim uintptr
}

func (w pageWipe) render(frame, outgoing []uint32, width, height int, phase float64) {
	if phase <= 0 {
		copy(frame, outgoing)
		return
	}
	clear(frame)
	if phase >= 1 {
		return
	}

	unit := w.pixel
	runIn, runOut := 8*unit, 76*unit
	travel := width + w.diagonal + runIn + runOut
	leading := int(phase*float64(travel)) - w.diagonal - runIn
	cutAt := func(y int) int { return leading + w.diagonal*y/max(1, height-1) }
	energy := min(1, 8*min(phase, 1-phase))
	ink := premultipliedPixel(w.ink, uint32(220*energy))
	accent := premultipliedPixel(w.accent, uint32(238*energy))
	rim := premultipliedPixel(w.rim, uint32(242*energy))
	for y := 0; y < height; y++ {
		cut := cutAt(y)
		row := frame[y*width : (y+1)*width]
		old := outgoing[y*width : (y+1)*width]
		keepFrom := clampToRow(cut, width)
		if w.reverse {
			copy(row[:width-keepFrom], old[:width-keepFrom])
		} else {
			copy(row[keepFrom:], old[keepFrom:])
		}
		w.stroke(row, cut-14*unit, cut+4*unit, ink)
		w.stroke(row, cut-11*unit, cut+unit, accent)
		w.stroke(row, cut-8*unit, cut-5*unit, rim)
	}

	// Staggered marks follow the leading edge, echoing the install button's speed lines.
	for _, mark := range [...]struct{ y, gap, length, alpha int }{
		{19, 20, 34, 125}, {45, 25, 44, 165}, {74, 19, 30, 135},
	} {
		y0 := height * mark.y / 100
		color := premultipliedPixel(w.rim, uint32(float64(mark.alpha)*energy))
		for y := y0; y < min(height, y0+2*unit); y++ {
			tip := cutAt(y) - mark.gap*unit
			w.stroke(frame[y*width:(y+1)*width], tip-mark.length*unit, tip, color)
		}
	}
}

func (w pageWipe) stroke(row []uint32, from, to int, color uint32) {
	if w.reverse {
		from, to = len(row)-to, len(row)-from
	}
	from, to = clampToRow(from, len(row)), clampToRow(to, len(row))
	for i := from; i < to; i++ {
		row[i] = color
	}
}

func clampToRow(x, width int) int {
	return min(width, max(0, x))
}

// COLORREF is 00BBGGRR; the 32-bit DIB stores premultiplied AARRGGBB.
func premultipliedPixel(color uintptr, alpha uint32) uint32 {
	red := uint32(color&255) * alpha / 255
	green := uint32(color>>8&255) * alpha / 255
	blue := uint32(color>>16&255) * alpha / 255
	return alpha<<24 | red<<16 | green<<8 | blue
}
