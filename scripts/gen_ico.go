package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"log"
	"os"

	"golang.org/x/image/draw"
)

// ICONDIR structure
type iconDir struct {
	Reserved uint16
	Type     uint16
	Count    uint16
}

// ICONDIRENTRY structure
type iconDirEntry struct {
	Width      uint8
	Height     uint8
	ColorCount uint8
	Reserved   uint8
	Planes     uint16
	BitCount   uint16
	BytesInRes uint32
	ImageOffset uint32
}

func main() {
	inputPath := "winres/icon.png"
	outputPath := "ui/icon.ico"

	file, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("Failed to open input: %v", err)
	}
	defer file.Close()

	srcImg, _, err := image.Decode(file)
	if err != nil {
		log.Fatalf("Failed to decode input: %v", err)
	}

	sizes := []int{16, 32, 48, 256}
	var pngBuffers [][]byte

	for _, size := range sizes {
		dstImg := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.BiLinear.Scale(dstImg, dstImg.Bounds(), srcImg, srcImg.Bounds(), draw.Over, nil)
		
		var buf bytes.Buffer
		if err := png.Encode(&buf, dstImg); err != nil {
			log.Fatalf("Failed to encode PNG for size %d: %v", size, err)
		}
		pngBuffers = append(pngBuffers, buf.Bytes())
	}

	out, err := os.Create(outputPath)
	if err != nil {
		log.Fatalf("Failed to create output: %v", err)
	}
	defer out.Close()

	// Write ICONDIR
	binary.Write(out, binary.LittleEndian, iconDir{0, 1, uint16(len(sizes))})

	offset := uint32(6 + len(sizes)*16)
	for i, size := range sizes {
		w := uint8(size)
		if size >= 256 {
			w = 0
		}
		h := w

		binary.Write(out, binary.LittleEndian, iconDirEntry{
			Width:      w,
			Height:     h,
			ColorCount: 0,
			Reserved:   0,
			Planes:     1,
			BitCount:   32,
			BytesInRes: uint32(len(pngBuffers[i])),
			ImageOffset: offset,
		})
		offset += uint32(len(pngBuffers[i]))
	}

	for _, buf := range pngBuffers {
		out.Write(buf)
	}

	log.Printf("Successfully generated multi-size ICO at %s", outputPath)
}
