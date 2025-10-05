package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/net/html"
)

func crawl(u string, output string, depth int, visited map[string]bool) {
	if depth < 0 {
		return
	}
	if visited[u] {
		return
	}
	visited[u] = true

	// get site
	resp, err := http.Get(u)
	if err != nil {
		log.Fatalf("Ошибка при запросе: %v", err)
	}
	defer resp.Body.Close()

	// reading bytes
	base, _ := url.Parse(u)
	body, err := io.ReadAll(resp.Body)
	links := extractLinks(base, bytes.NewReader(body))

	if err != nil {
		log.Fatalf("Ошибка при чтении ответа: %v", err)
	}

	// crate filePath
	fileName := strconv.FormatInt(time.Now().Unix(), 10) + "index.html"
	filePath := filepath.Join(output, fileName)

	err = os.WriteFile(filePath, body, 0644)
	if err != nil {
		log.Fatalf("Ошибка при загрузке: %v", err)
	}
	if err != nil {
		log.Fatalf("Ошиька при преобразованиях в base: %v", err)
	}

	fmt.Println(links)
	for _, val := range links {
		crawl(val, output, depth-1, visited)
	}
}

func extractLinks(base *url.URL, r io.Reader) []string {
	var links []string
	doc, err := html.Parse(r)
	if err != nil {
		log.Fatal(err)
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a", "link":
				for _, attr := range n.Attr {
					if attr.Key == "href" {
						u, _ := url.Parse(attr.Val)
						abs := base.ResolveReference(u)
						links = append(links, abs.String())
					}
				}
			case "img", "script":
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						u, _ := url.Parse(attr.Val)
						abs := base.ResolveReference(u)
						links = append(links, abs.String())
					}
				}
			}
		}
	}
	return links
}

func main() {
	depth := flag.Int("depth", 1, "Глубина рекурсии")
	output := flag.String("output", "mirror", "Каталог для сохранения")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatalln("Not u")
	}
	u := flag.Args()[0]

	resp, err := http.Get(u)
	if err != nil {
		log.Fatalf("Ошибка при запросе: %v", err)
	}
	defer resp.Body.Close()

	err = os.MkdirAll(*output, 0755)
	if err != nil {
		log.Fatalf("Не удалось создать папку: %v", err)
	}
	visited := make(map[string]bool)
	crawl(u, *output, *depth, visited)

}
