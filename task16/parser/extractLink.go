package parser


import (
	"io"
	"log"
	"net/url"
	"golang.org/x/net/html"
)

func ExtractLinks(base *url.URL, r io.Reader) []string {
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
						if abs.Hostname() == base.Hostname() {
							links = append(links, abs.String())
						}
					}
				}
			case "img", "script":
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						u, _ := url.Parse(attr.Val)
						attr.Val = u.Path
						abs := base.ResolveReference(u)
						if abs.Hostname() == base.Hostname() {
							links = append(links, abs.String())
						}
					}
				}
			}
		}
	}
	return links
}
