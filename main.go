package main

import (
	"flag"
	"math/rand"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	Up = iota
	Down
	Right
	Left
)

var Color = []uint32{
	0xFF_FF0000, // Red //
	0xFF_00FF00, // Green //
	0xFF_FFFF00, // Yellow //
	0xFF_0000FF, // Blue //
	0xFF_FF00FF, // Purple //
	0xFF_00FFFF, // Cyan //
}

func main() {
	width := flag.Int("w", 900, "Window width")
	height := flag.Int("h", 300, "Window height")
	numPath := flag.Int("n", 1, "Number of line")
	isCentered := flag.Bool("c", false, "Position every line start at center")
	linePixelSize := flag.Int("s", 1, "Size of a pixel line")
	lightMode := flag.Bool("lm", false, "Enable light mode")
	lineLength := flag.Int("ll", 1, "Lenght of line")
	lineRandomOffset := flag.Int("lo", 1, "Set random number to add to basic length of line")
	refreshRate := flag.Int("rr", 1, "Set refresh rate in milliseconds")

	flag.Parse()

	var rect = make([]sdl.Rect, *numPath)
	var color = make([]uint32, *numPath)

	for i, c := 0, 0; i < *numPath; i, c = i+1, c+1 {
		rect[i] = sdl.Rect{
			W: int32(*linePixelSize),
			H: int32(*linePixelSize),
		}

		if !*isCentered {
			rect[i].Y = int32(rand.Int31n(int32(*height)))
			rect[i].X = int32(rand.Int31n(int32(*width)))

		} else {
			rect[i].Y = int32(*height) / 2
			rect[i].X = int32(*width) / 2
		}

		if c == len(Color) {
			c = 0
		}

		color[i] = Color[c]
	}

	var err error

	err = sdl.Init(sdl.INIT_VIDEO)
	if err != nil {
		panic(err)
	}

	window, err := sdl.CreateWindow("Random walk", sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED, int32(*width), int32(*height), 0)
	if err != nil {
		panic(err)
	}

	defer window.Destroy()
	defer sdl.Quit()

	surface, err := window.GetSurface()
	if err != nil {
		panic(err)
	}

	var background uint32 = 0x191919
	if *lightMode {
		background = 0xEEEEEE
	}

	surface.FillRect(&sdl.Rect{X: 0, Y: 0, W: int32(*width), H: int32(*height)}, background)

	vec := &sdl.Rect{X: 0, Y: 0}

	isGameRunning := true

	for isGameRunning {
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch event.(type) {
			case *sdl.QuitEvent:
				isGameRunning = false
			}
		}

		for c := 0; c < *numPath; c += 1 {
			switch rand.Intn(4) {
			case Up:
				vec.Y = -1
			case Down:
				vec.Y = 1
			case Left:
				vec.X = -1
			case Right:
				vec.X = 1
			}

			for i := 0; i < *lineLength+rand.Intn(*lineRandomOffset); i += 1 {
				rect[c].X += vec.X
				rect[c].Y += vec.Y
				surface.FillRect(&rect[c], color[c])
			}

			vec.Y = 0
			vec.X = 0
		}

		window.UpdateSurface()

		time.Sleep(time.Duration(*refreshRate) * time.Millisecond)
	}
}
