package media

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"

	// The decoders register themselves.
	_ "image/gif"

	"github.com/gen2brain/webp"
)

const (
	quality = 85
	// maxPixels keeps a small file from unpacking into gigabytes of memory. A
	// 24 megapixel photo needs about half a gigabyte.
	maxPixels = 30_000_000
)

var widths = []int{320, 640, 960, 1280, 1920}

type variant struct{ key, path string }

var errTooLarge = errors.New("the picture has too many pixels")

// onePicture lets one upload at a time unpack its picture, to bound the memory.
var onePicture sync.Mutex

// writeVariants writes the picture as WebP and in every smaller width, and
// returns what it has written, also when it fails halfway.
func writeVariants(root *os.Root, file *File, content []byte) ([]variant, error) {
	var encode func(image.Image) ([]byte, error)
	switch file.MimeType {
	case "image/jpeg":
		encode = asJPEG
	case "image/png":
		encode = asPNG
	case "image/webp":
		encode = asWebP
	default:
		return nil, nil
	}
	if file.Width == nil {
		return nil, image.ErrFormat
	}
	if uint64(*file.Width)*uint64(*file.Height) > maxPixels {
		return nil, errTooLarge
	}

	onePicture.Lock()
	defer onePicture.Unlock()
	picture, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	var variants []variant
	base := strings.TrimSuffix(file.Path, path.Ext(file.Path))
	save := func(key, suffix, extension string, picture image.Image, encode func(image.Image) ([]byte, error)) error {
		encoded, err := encode(picture)
		if err != nil {
			return err
		}
		name := base + "-" + suffix + "." + extension
		if _, err := write(root, name, encoded); err != nil {
			return err
		}
		variants = append(variants, variant{key: key, path: name})

		return nil
	}

	if err := save("webp", "original", "webp", picture, asWebP); err != nil {
		return variants, err
	}
	size := picture.Bounds()
	for _, width := range widths {
		if width >= size.Dx() {
			break
		}
		smaller := shrink(picture, width, max(1, (size.Dy()*width+size.Dx()/2)/size.Dx()))
		name := strconv.Itoa(width)
		if err := save(name, name, file.Extension, smaller, encode); err != nil {
			return variants, err
		}
		if file.Extension == "webp" {
			variants = append(variants, variant{key: name + "_webp", path: variants[len(variants)-1].path})
		} else if err := save(name+"_webp", name, "webp", smaller, asWebP); err != nil {
			return variants, err
		}
	}

	return variants, nil
}

func asJPEG(picture image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := jpeg.Encode(&out, picture, &jpeg.Options{Quality: quality})

	return out.Bytes(), err
}

func asPNG(picture image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, picture)

	return out.Bytes(), err
}

func asWebP(picture image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := webp.Encode(&out, picture, webp.Options{Quality: quality, Method: webp.DefaultMethod})

	return out.Bytes(), err
}

// shrink averages the source pixels under every new pixel. It unpacks one row at
// a time, because a complete large picture would take hundreds of megabytes.
func shrink(source image.Image, width, height int) *image.RGBA {
	bounds := source.Bounds()
	result := image.NewRGBA(image.Rect(0, 0, width, height))
	row := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), 1))
	scaleX, scaleY := float32(bounds.Dx())/float32(width), float32(bounds.Dy())/float32(height)
	sums, narrow := make([]float32, width*4), make([]float32, width*4)

	y := 0
	end := scaleY
	for from := range bounds.Dy() {
		draw.Draw(row, row.Rect, source, image.Pt(bounds.Min.X, bounds.Min.Y+from), draw.Src)
		narrowRow(row.Pix, narrow, scaleX)

		// A source row can end in one new row and begin the next.
		rest := float32(1)
		for y < height-1 && float32(from+1) >= end {
			part := rest - (float32(from+1) - end)
			addRow(sums, narrow, part)
			storeRow(result.Pix[y*result.Stride:], sums, scaleX*scaleY)
			rest -= part
			y++
			end = scaleY * float32(y+1)
		}
		addRow(sums, narrow, rest)
	}
	storeRow(result.Pix[y*result.Stride:], sums, scaleX*scaleY)

	return result
}

// narrowRow adds up the pixels of one source row that fall into each new pixel.
func narrowRow(pixels []uint8, narrow []float32, scale float32) {
	clear(narrow)
	last := len(narrow)/4 - 1
	x := 0
	end := scale
	for from := range len(pixels) / 4 {
		rest := float32(1)
		pixel := pixels[from*4 : from*4+4]
		for x < last && float32(from+1) >= end {
			part := rest - (float32(from+1) - end)
			for c, value := range pixel {
				narrow[x*4+c] += float32(value) * part
			}
			rest -= part
			x++
			end = scale * float32(x+1)
		}
		for c, value := range pixel {
			narrow[x*4+c] += float32(value) * rest
		}
	}
}

func addRow(sums, narrow []float32, part float32) {
	for i, value := range narrow {
		sums[i] += value * part
	}
}

func storeRow(pixels []uint8, sums []float32, area float32) {
	for i, sum := range sums {
		pixels[i] = uint8(min(255, sum/area+0.5))
		sums[i] = 0
	}
}
