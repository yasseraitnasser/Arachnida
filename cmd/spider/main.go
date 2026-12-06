package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"golang.org/x/net/html"
)

var (
	recursive bool
	depth     int
	outDir    string
)

func parseInput() {
	flag.BoolVar(&recursive, "r", false, "recursively downloads the images.")
	flag.IntVar(&depth, "l", 5, "the maximum depth level of the recursive download.")
	flag.StringVar(&outDir, "p", "./data/", "the path where the downloaded files will be saved")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] URL\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	if depth < 1 {
		log.Println("Error: Depth should be >= 1")
		os.Exit(2)
	}

	u, err := url.Parse(flag.Arg(0))
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}

	if u.Scheme != "https" && u.Scheme != "http" {
		log.Println("Error: HTTP or HTTPS only")
		os.Exit(2)
	}
	if u.Host == "" {
		log.Println("Error: Host is not specified")
		os.Exit(2)
	}
}

func fetch() (*http.Response, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("GET", flag.Arg(0), nil)
	req.Header.Set("User-Agent", "MyEducationalScript me@example.com")

	resp, err := client.Do(req)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	if resp.StatusCode == 404 {
		resp.Body.Close()
		log.Println("Error: Page Not Found")
		return nil, errors.New("Error: Page Not Found")
	}
	if resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		resp.Body.Close()
		log.Println("Error: Content-Type not compatible")
		return nil, errors.New("Error: Content-Type not compatible")
	}

	return resp, nil
}

func extractImages(body io.Reader) {
	z := html.NewTokenizer(body)

	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		fmt.Println(tt)
	}

	// if _, err := io.Copy(os.Stdout, body); err != nil {
	// 	log.Print(err)
	// 	return
	// }
}

func main() {
	parseInput()

	resp, err := fetch()
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body := io.LimitReader(resp.Body, 1024*1024*1024)

	extractImages(body)
}
