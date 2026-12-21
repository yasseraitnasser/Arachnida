package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var (
	isRecursive bool
	depth       int
	outDir      string
	inputURL    *url.URL
)

var imageExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".bmp"}

func parseInput() {
	flag.BoolVar(&isRecursive, "r", false, "recursively downloads the images.")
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
		log.Println("depth is less than 1")
		os.Exit(2)
	}

	var err error
	inputURL, err = url.Parse(flag.Arg(0))
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}

	if inputURL.Scheme != "https" && inputURL.Scheme != "http" {
		log.Println("HTTP or HTTPS only")
		os.Exit(2)
	}
	if inputURL.Host == "" {
		log.Println("host is not specified")
		os.Exit(2)
	}

	if !isRecursive {
		depth = 1
	}
}

func sendRequest(link string, client *http.Client) (*http.Response, error) {
	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MyEducationalScript me@example.com")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected HTTP status %s from url %s", resp.Status, link)
	}

	if !strings.HasPrefix(resp.Header.Get("content-type"), "text/html") {
		resp.Body.Close()
		return nil, fmt.Errorf("content-Type not compatible")
	}

	return resp, nil
}

func imageTag(token html.Token) (string, bool) {
	for _, attr := range token.Attr {
		if attr.Key == "src" && attr.Val != "" {
			return attr.Val, true
		}
	}

	return "", false
}

func anchorTag(token html.Token) (string, bool) {
	for _, attr := range token.Attr {
		if attr.Key == "href" && attr.Val != "" {
			return attr.Val, true
		}
	}

	return "", false
}

func resolveURL(val string, base *url.URL) (string, error) {
	ref, err := url.Parse(val)
	if err != nil {
		return "", err
	}

	return base.ResolveReference(ref).String(), nil
}

func extractResources(client *http.Client, body io.Reader, baseURL *url.URL, d int) ([]string, error) {
	tokenizer := html.NewTokenizer(body)

	var images []string

	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			if tokenizer.Err() == io.EOF {
				return images, nil
			}
			return nil, tokenizer.Err()

		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()

			switch token.Data {
			case "img":
				imageURL, imageURLExists := imageTag(token)
				if !imageURLExists {
					continue
				}

				resolvedURL, err := resolveURL(imageURL, baseURL)
				if err != nil {
					log.Println("bad URL", imageURL)
					continue
				}
				images = append(images, resolvedURL)

			case "a":
				anchorURL, anchorURLExsits := anchorTag(token)
				if !anchorURLExsits {
					continue
				}

				resolvedURL, err := resolveURL(anchorURL, baseURL)
				if err != nil {
					log.Println("bad URL", anchorURL)
					continue
				}
				crawl(client, resolvedURL, d-1)
			}
		}
	}
}

func downloadImages(client *http.Client, images []string) {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Println(err)
		return
	}

	for _, image := range images {
		req, err := http.NewRequest("GET", image, nil)
		if err != nil {
			log.Println(err)
			continue
		}
		req.Header.Set("User-Agent", "MyEducationalScript me@example.com")

		func() {
			resp, err := client.Do(req)
			if err != nil {
				log.Println(err)
				return
			}
			defer resp.Body.Close()

			body := io.LimitReader(resp.Body, 10*1024*1024)

			if resp.StatusCode != http.StatusOK {
				log.Println("Unexpected HTTP status:", resp.Status)
				return
			}

			if !strings.HasPrefix(resp.Header.Get("content-type"), "image/") {
				log.Println("Response is not an image:", image)
				return
			}

			filename := path.Base(image)
			if filename == "." || filename == "/" || filename == ".." {
				log.Println("Invalid filename:", filename)
				return
			}

			ext := filepath.Ext(filename)
			if !slices.Contains(imageExtensions, ext) {
				log.Println("Invalid extension:", ext)
				return
			}

			destination := filepath.Join(outDir, filename)

			file, err := os.OpenFile(destination, os.O_CREATE|os.O_RDWR, 0644)
			if err != nil {
				log.Println(err)
				return
			}

			_, copyErr := io.Copy(file, body)
			closeErr := file.Close()

			if copyErr != nil {
				log.Println(err)
				os.Remove(destination)
				return
			}
			if closeErr != nil {
				log.Println(err)
				os.Remove(destination)
				return
			}
		}()
	}
}

func crawl(client *http.Client, link string, d int) {
	if d <= 0 {
		return
	}

	resp, err := sendRequest(link, client)
	if err != nil {
		log.Print(err)
		return
	}
	defer resp.Body.Close()

	body := io.LimitReader(resp.Body, 10*1024*1024)

	respRequestURL := resp.Request.URL
	images, err := extractResources(client, body, respRequestURL, d)
	if err != nil {
		log.Print(err)
		return
	}

	downloadImages(client, images)
}

func main() {
	parseInput()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	crawl(client, inputURL.String(), depth)
}
