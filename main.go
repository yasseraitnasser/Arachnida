package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

var (
	recursive bool
	depth     int
	path      string
)

func parseInput() {
	flag.BoolVar(&recursive, "r", false, "recursively downloads the images.")
	flag.IntVar(&depth, "l", 5, "the maximum depth level of the recursive download.")
	flag.StringVar(&path, "p", "./data/", "the path where the downloaded files will be saved")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [URL]\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
}

func main() {
	parseInput()

	// fmt.Println("recursive:", recursive)
	// fmt.Println("depth:", depth)
	// fmt.Println("path:", path)
	// fmt.Println("tail:", flag.Args())

	url := flag.Arg(0)
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(string(body))
}
