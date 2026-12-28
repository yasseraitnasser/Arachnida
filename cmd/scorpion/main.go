package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"time"
)

type Metadata struct {
	Filename  string    `json:"filename"`
	Format    string    `json:"format"`
	SizeBytes int64     `json:"size_bytes"`
	SizeMB    float64   `json:"size_mb"`
	ModTime   time.Time `json:"mod_time"`
	Width     int       `json:"width,omitempty"`
	Height    int       `json:"height,omitempty"`
}

var png = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
var jpgJFIF = []byte{0xff, 0xd8, 0xff, 0xe0}            // JPGJFIF
var jpgEXIF = []byte{0xff, 0xd8, 0xff, 0xe1}            // JPGEXIF
var gif87a = []byte{0x47, 0x49, 0x46, 0x38, 0x37, 0x61} // GIF87a
var gif89a = []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61} // GIF89a
var bmp = []byte{0x42, 0x4d}                            // "BM"
var pdf = []byte{0x25, 0x50, 0x44, 0x46}                // "%PDF"

func getFormat(buffer []byte) (string, error) {
	switch {
	case bytes.HasPrefix(buffer, jpgEXIF):
		return "jpgEXIF", nil

	case bytes.HasPrefix(buffer, jpgJFIF):
		return "jpgJFIF", nil

	case bytes.HasPrefix(buffer, png):
		return "png", nil

	case bytes.HasPrefix(buffer, gif87a):
		return "gif87a", nil

	case bytes.HasPrefix(buffer, gif89a):
		return "gif89a", nil

	case bytes.HasPrefix(buffer, bmp):
		return "bmp", nil

	case bytes.HasPrefix(buffer, pdf):
		return "pdf", nil

	default:
		return "", errors.New("format not identfied")
	}
}

func identifyFormat(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	buffer := make([]byte, 8)
	_, err = file.Read(buffer)
	if err != nil {
		return "", err
	}

	return getFormat(buffer)
}

func determineModTime(fileStat os.FileInfo) (time.Time, error) {
	return fileStat.ModTime(), nil
}

func determineSize(fileStat os.FileInfo) (int64, float64, error) {
	sizeBytes := fileStat.Size()
	sizeMB := float64(sizeBytes) / (1024 * 1024)

	return sizeBytes, sizeMB, nil
}

func main() {
	for _, arg := range os.Args[1:] {
		format, err := identifyFormat(arg)
		if err != nil {
			log.Println(err)
			return
		}

		fileStat, err := os.Stat(arg)
		if err != nil {
			return
		}

		modTime, err := determineModTime(fileStat)
		if err != nil {
			log.Println(err)
			return
		}

		sizeBytes, sizeMB, err := determineSize(fileStat)
		if err != nil {
			log.Println(err)
			return
		}

		metadata := Metadata{
			Filename:  arg,
			Format:    format,
			SizeBytes: sizeBytes,
			SizeMB:    sizeMB,
			ModTime:   modTime,
		}

		output, _ := json.MarshalIndent(metadata, "", "	")
		fmt.Println(string(output))
	}
}
