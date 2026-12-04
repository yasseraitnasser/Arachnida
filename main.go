package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	var (
		recursive bool
		depth     int
		path      string
	)

	flag.BoolVar(&recursive, "r", false, "recursively downloads the images.")
	flag.IntVar(&depth, "l", 5, "the maximum depth level of the recursive download.")
	flag.StringVar(&path, "p", "./data/", "the path where the downloaded files will be saved")

	flag.Parse()

	fmt.Println("recursive:", recursive)
	fmt.Println("depth:", depth)
	fmt.Println("path:", path)
	fmt.Println("tail:", flag.Args())

	resp, err := http.Get(flag.Args()[0])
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
