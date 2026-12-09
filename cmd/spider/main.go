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
	"strings"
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

	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html; charset=utf-8") {
		// WARN: Content-Type is not explicitly UTF-8
		// if resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		resp.Body.Close()
		log.Println("Error: Content-Type not compatible")
		return nil, errors.New("Error: Content-Type not compatible")
	}

	return resp, nil
}

func resolveURL(val string, base *url.URL) (*url.URL, error) {
	ref, err := url.Parse(val)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	return base.ResolveReference(ref), nil
}

func extractImages(body io.Reader, baseURL *url.URL) ([]string, error) {
	doc, err := html.Parse(body)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	var imagesURLs []string

	for node := range doc.Descendants() {
		if node.Type != html.ElementNode || node.Data != "img" {
			continue
		}

		for _, attr := range node.Attr {
			if attr.Key != "src" || attr.Val == "" {
				continue
			}

			resolvedURL, err := resolveURL(attr.Val, baseURL)
			if err != nil {
				return nil, err
			}

			imagesURLs = append(imagesURLs, resolvedURL.String())
			break
		}
	}

	return imagesURLs, nil
}

func main() {
	parseInput()

	resp, err := fetch()
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body := io.LimitReader(resp.Body, 1024*1024*1024)

	images, err := extractImages(body, resp.Request.URL)
	if err != nil {
		return
	}

	for _, image := range images {
		fmt.Println(image)
	}
}
