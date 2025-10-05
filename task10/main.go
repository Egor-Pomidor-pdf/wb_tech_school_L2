package main

import (
	"bufio"
	"flag"
	"fmt"
	"strconv"

	// "io"
	"log"
	"os"
	"sort"
	"strings"
)

func main() {
	reverse := flag.Bool("r", false, "Сортировать в обратном порядке")
	column := flag.Int("k", 1, "номер столбца для сортировки")
	isNumber := flag.Bool("n", false, "сортировать по числовому значению (строки интерпретируются как числа)")
	isUnique := flag.Bool("u", false, "не выводить повторяющиеся строки (только уникальные)")


	var newVals []string
	for _, val := range os.Args{
		if val[0] == '-' && len(val) > 2 {
			for _, ch := range val[1:] {
				newVals = append(newVals, "-"+string(ch))
			}
		} else {
			newVals = append(newVals, val)
		}
	}
	os.Args = newVals

	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("укажи имя файла, например: go run main.go -r input.txt")
	}

	fileName := flag.Args()[0]

	f, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()


	var lines []string
	uniqueMap :=  make(map[string]bool)
	var st string
	scanner := bufio.NewScanner(f)
	
	
	if *isUnique {
	for scanner.Scan() {
		st = scanner.Text()
		if _, exist := uniqueMap[st]; exist == false {
			lines = append(lines, st)
			uniqueMap[st] = true
		}
	} } else {
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	
	sort.Slice(lines, func(i, j int) bool {
		a := strings.Split(lines[i], "\t")
		b := strings.Split(lines[j], "\t")
		if *isNumber {
			aN, err1 := strconv.Atoi(a[*column-1])
			bN, err2 := strconv.Atoi(b[*column-1])

			if err1 == nil && err2 == nil {
				return aN < bN
			}
		}
		return a[*column-1] < b[*column-1]
	})


	if *reverse {
		for i := len(lines) - 1; i >= 0; i-- {
			fmt.Println(lines[i])
		}
	} else {
		for _, line := range lines {
			fmt.Println(line)
		}
	}
}