package crawler

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"wget/parser"
	"wget/utils"

	"golang.org/x/net/html"
)

func CreateLocalPath(attrVal string, output string) string {
	u, _ := url.Parse(attrVal)
	path := u.Path
	if !strings.Contains(path, ".") {
		path = filepath.Join(path, "index.html")
	}
	// filePathResolve := utils.UrlToPath(*u)
	filePath := filepath.Join(output, path)
	return  filePath
}




func Crawl(u string, output string, depth int, visited map[string]bool) {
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
	links := parser.ExtractLinks(base, bytes.NewReader(body))
	if err != nil {
		log.Fatalf("Ошибка при чтении ответа: %v", err)
	}


	// делаем то что потом будет путем для MkDirAll
	fPath := filepath.Join(output, base.Path)
	if strings.Contains(fPath, ".") {
		fPath = filepath.Dir(fPath)
	}
	err = os.MkdirAll(fPath, 0750)
	if err != nil {
		log.Fatalf("Ошибка при create path: %v", err)
	}


		// create file html
	filePathResolve := utils.UrlToPath(*base)
	filePath := filepath.Join(output, filePathResolve)



	// меняем на локальные ссылки
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	var buf bytes.Buffer
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a", "link":
				for i := range n.Attr {
					if n.Attr[i].Key == "href" {
						tag := CreateLocalPath(n.Attr[i].Val, output)
						rel, err := filepath.Rel(fPath, tag)
						if err != nil {
							log.Fatal(err)
						}
						n.Attr[i].Val = rel 
					}
				}
			case "img", "script":
				for i := range n.Attr {
					if n.Attr[i].Key == "src" {
						tag := CreateLocalPath(n.Attr[i].Val, output)
						rel, err := filepath.Rel(fPath, tag)
						if err != nil {
							log.Fatal(err)
						}
						n.Attr[i].Val = rel 
					}
				}
			}
		}
	}
	html.Render(&buf, doc)
	fmt.Printf("base: %v\n", base)

	


	err = os.WriteFile(filePath, buf.Bytes(), 0644)
	if err != nil {
		log.Fatalf("Ошибка при загрузке: %v", err)
	}
	if err != nil {
		log.Fatalf("Ошиька при преобразованиях в base: %v", err)
	}

	for _, val := range links {
		Crawl(val, output, depth-1, visited)
	}
}
