package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
)

var png = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
var jpgJFIF = []byte{0xff, 0xd8, 0xff, 0xe0}            // JPGJFIF
var jpgEXIF = []byte{0xff, 0xd8, 0xff, 0xe1}            // JPGEXIF
var gif87a = []byte{0x47, 0x49, 0x46, 0x38, 0x37, 0x61} // GIF87a
var gif89a = []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61} // GIF89a
var bmp = []byte{0x42, 0x4d}                            // "BM"
var pdf = []byte{0x25, 0x50, 0x44, 0x46}                // "%PDF"

func identifyFormat(byteSlice []byte) (string, error) {
	switch {
	case bytes.HasPrefix(byteSlice, jpgEXIF):
		return "jpgEXIF", nil

	case bytes.HasPrefix(byteSlice, jpgJFIF):
		return "jpgJFIF", nil

	case bytes.HasPrefix(byteSlice, png):
		return "png", nil

	case bytes.HasPrefix(byteSlice, gif87a):
		return "gif87a", nil

	case bytes.HasPrefix(byteSlice, gif89a):
		return "gif89a", nil

	case bytes.HasPrefix(byteSlice, bmp):
		return "bmp", nil

	case bytes.HasPrefix(byteSlice, pdf):
		return "pdf", nil

	default:
		return "", errors.New("format not identfied")
	}
}

func main() {
	for _, arg := range os.Args[1:] {
		file, err := os.Open(arg)
		if err != nil {
			log.Println(err)
			return
		}

		buffer := make([]byte, 8)
		_, err = file.Read(buffer)
		if err != nil {
			log.Println(err)
			return
		}

		format, err := identifyFormat(buffer)
		if err != nil {
			log.Println(err)
			return
		}

		err = file.Close()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(format)
	}
}
