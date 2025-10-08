package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"wget/crawler"
)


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
	crawler.Crawl(u, *output, *depth, visited)

}
