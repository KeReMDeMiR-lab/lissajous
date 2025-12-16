package main

import (
	"image"
	"image/color"
	"image/gif"
	"io"
	"math"
	"math/rand"
	"os"
)
var palette = []color.Color{color.Black, color.White}

const (
	whiteIndex = 0
	 blackIndex = 1
)

func main(){
	lissajous(os.Stdout)
}

func lissajous(out io.Writer){
	const (
		cycles = 4 // number of complete x oscillator revolutions
		res = 0.0001 // angular resolution
		size = 150 // image canvas covers [-size..+size]
		nframes = 128 // number of animation frames
		delay = 5 // delay between frames in 10ms units
	)
	freq := rand.Float64()*3.0
	anim := gif.GIF{LoopCount: nframes}
	phase := 0.0
	for i := 0; i<nframes; i++ {
		rect:=image.Rect(0, 0, 2*size+1, 2*size+1)
		image := image.NewPaletted(rect, palette)
		for t := 0.0; t<2*cycles*math.Pi; t+=res {
			x := math.Sin(t)
			y := math.Sin(t*freq + phase)
			image.SetColorIndex(size+int(x*size+0.5), size+int(y*size+0.5), blackIndex)
		}
		phase += 0.1
		anim.Delay = append(anim.Delay, delay)
		anim.Image = append(anim.Image, image)
	}
	gif.EncodeAll(out, &anim)
}