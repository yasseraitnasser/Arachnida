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

type PageResources struct {
	Images []url.URL
	Links  []string
}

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

func sendRequest() (*http.Client, *http.Response, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("GET", flag.Arg(0), nil)
	req.Header.Set("User-Agent", "MyEducationalScript me@example.com")

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("%v", err)
	}

	if resp.StatusCode == 404 {
		resp.Body.Close()
		return nil, nil, fmt.Errorf("Error: Page Not Found")
	}

	// WARN: Content-Type is not explicitly UTF-8
	// if resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html; charset=utf-8") {
		resp.Body.Close()
		return nil, nil, fmt.Errorf("Error: Content-Type not compatible")
	}

	return client, resp, nil
}

func resolveURL(val string, base *url.URL) (*url.URL, error) {
	ref, err := url.Parse(val)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	return base.ResolveReference(ref), nil
}

func extractResources(body io.Reader, baseURL *url.URL) (PageResources, error) {
	var resources PageResources

	doc, err := html.Parse(body)
	if err != nil {
		log.Print(err)
		return resources, err
	}

	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}

		for _, attr := range node.Attr {
			if attr.Val == "" {
				continue
			}

			switch {
			case node.Data == "img" && attr.Key == "src":
				resolvedURL, err := resolveURL(attr.Val, baseURL)
				if err != nil {
					return resources, err
				}

				resources.Images = append(resources.Images, *resolvedURL)

			case node.Data == "a" && attr.Key == "href":
				resolvedURL, err := resolveURL(attr.Val, baseURL)
				if err != nil {
					return resources, err
				}

				resources.Links = append(resources.Links, resolvedURL.String())
			}
		}
	}

	return resources, nil
}

func downloadImages(client *http.Client, images []url.URL) error {
	for _, image := range images {
		resp, err := client.Get(image.String())
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("Unexpected HTTP status: %s", resp.Status)
		}

		if !strings.HasPrefix(resp.Header.Get("content-type"), "image/") {
			return fmt.Errorf("response is not an image")
		}

		filename := path.Base(image.Path)
		if filename == "." || filename == "/" || filename == ".." {
			return fmt.Errorf("invalid filename")
		}

		if err := os.MkdirAll(outDir, 0755); err != nil {
			return err
		}

		destination := filepath.Join(outDir, filename)

		file, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_RDONLY|os.O_EXCL, 0644)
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
	}

	return nil
}

func main() {
	parseInput()

	client, resp, err := sendRequest()
	if err != nil {
		log.Println(err)
		return
	}
	defer resp.Body.Close()

	body := io.LimitReader(resp.Body, 1024*1024*1024)

	resources, err := extractResources(body, resp.Request.URL)
	if err != nil {
		log.Println(err)
		return
	}

	err = downloadImages(client, resources.Images)
	if err != nil {
		log.Println(err)
		return
	}
}
