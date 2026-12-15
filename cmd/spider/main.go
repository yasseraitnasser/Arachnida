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
		log.Println("Error: Depth should be >= 1")
		os.Exit(2)
	}

	var err error
	inputURL, err = url.Parse(flag.Arg(0))
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}

	if inputURL.Scheme != "https" && inputURL.Scheme != "http" {
		log.Println("Error: HTTP or HTTPS only")
		os.Exit(2)
	}
	if inputURL.Host == "" {
		log.Println("Error: Host is not specified")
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
		return nil, fmt.Errorf("Error: Unexpected HTTP status")
	}

	if !strings.HasPrefix(resp.Header.Get("content-type"), "text/html") {
		resp.Body.Close()
		return nil, fmt.Errorf("Error: Content-Type not compatible")
	}

	return resp, nil
}

func imageTag(token html.Token) string {
	for _, attr := range token.Attr {
		if attr.Key == "src" && attr.Val != "" {
			return attr.Val
		}
	}

	return ""
}

func anchorTag(token html.Token) string {
	for _, attr := range token.Attr {
		if attr.Key == "href" && attr.Val != "" {
			return attr.Val
		}
	}

	return ""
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

			if token.Data == "img" {
				imageURL := imageTag(token)
				if imageURL != "" {
					resolvedURL, err := resolveURL(imageURL, baseURL)
					if err != nil {
						log.Println("Error: Bad URL")
						continue
					}
					images = append(images, resolvedURL)
				}
			}

			if token.Data == "a" {
				anchorURL := anchorTag(token)
				if anchorURL != "" {
					resolvedURL, err := resolveURL(anchorURL, baseURL)
					if err != nil {
						log.Println("Error: Bad URL")
						continue
					}
					crawl(client, resolvedURL, d-1)
				}
			}
		}
	}
}

func downloadImages(client *http.Client, images []string) error {
	for _, image := range images {
		req, err := http.NewRequest("GET", image, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "MyEducationalScript me@example.com")

		resp, err := client.Do(req)
		if err != nil {
			return err
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("Unexpected HTTP status: %s,", resp.Status)
		}

		if !strings.HasPrefix(resp.Header.Get("content-type"), "image/") {
			return fmt.Errorf("Response is not an image")
		}

		filename := path.Base(image)
		if filename == "." || filename == "/" || filename == ".." {
			return fmt.Errorf("Invalid filename")
		}

		if err := os.MkdirAll(outDir, 0755); err != nil {
			return err
		}

		destination := filepath.Join(outDir, filename)

		file, err := os.OpenFile(destination, os.O_CREATE|os.O_RDWR, 0644)
		if err != nil {
			return err
		}

		_, copyErr := io.Copy(file, resp.Body)
		closeErr := file.Close()

		if copyErr != nil {
			os.Remove(destination)
			return copyErr
		}
		if closeErr != nil {
			os.Remove(destination)
			return closeErr
		}

		resp.Body.Close()
	}

	return nil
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

	body := io.LimitReader(resp.Body, 1024*1024*1024)

	respRequestURL := resp.Request.URL
	resp.Body.Close()
	images, err := extractResources(client, body, respRequestURL, d)
	if err != nil {
		log.Print(err)
		return
	}

	err = downloadImages(client, images)
	if err != nil {
		log.Print(err)
		return
	}
}

func main() {
	parseInput()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	crawl(client, inputURL.String(), depth)
}
