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

type SortConfig struct {
	Column   int
	Reverse  bool
	IsNumber bool
	IsUnique bool
}

func compareLines(a, b string, cfg SortConfig) bool {
	colsA := strings.Split(a, "\t");
	colsB := strings.Split(b, "\t");

	valA := colsA[cfg.Column-1]
	valB := colsB[cfg.Column-1]

	if cfg.IsNumber {
		nA, errA := strconv.Atoi(valA)
		nB, errB := strconv.Atoi(valB)
		if errA == nil && errB == nil {
			if cfg.Reverse {
				return nA > nB
			}
			return nA < nB
		}
	}

	if cfg.Reverse {
		return valA > valB
	}
	return valA < valB
}


func sortBlock(block []string, cfg SortConfig) []string {
	if cfg.IsUnique {
		uniqueMap := make(map[string]bool)
		uniqueBlock := []string{}
		for _, line := range block {
			if !uniqueMap[line] {
				uniqueBlock = append(uniqueBlock, line)
				uniqueMap[line] = true
			}
		}
		block = uniqueBlock
	}

	sort.Slice(block, func(i, j int) bool {
		return compareLines(block[i], block[j], cfg)
	})

	return block
}

func main() {
	reverse := flag.Bool("r", false, "Сортировать в обратном порядке")
	column := flag.Int("k", 1, "номер столбца для сортировки")
	isNumber := flag.Bool("n", false, "сортировать по числовому значению (строки интерпретируются как числа)")
	isUnique := flag.Bool("u", false, "не выводить повторяющиеся строки (только уникальные)")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("укажи имя файла, например: go run main.go -r input.txt")
	}

	fileName := flag.Args()[0]

	cfg := SortConfig{
		Column:   *column,
		Reverse:  *reverse,
		IsNumber: *isNumber,
		IsUnique: *isUnique,
	}



	var newArgs []string
	for _, val := range os.Args{
		if val[0] == '-' && len(val) > 2 {
			for _, ch := range val[1:] {
				newArgs = append(newArgs, "-"+string(ch))
			}
		} else {
			newArgs = append(newArgs, val)
		}
	}
	os.Args = newArgs

	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	const blockSize = 1000 
	var block []string
	var tempFiles []string
	blockIndex := 0
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		block = append(block, scanner.Text())
		if len(block) >= blockSize {
			block = sortBlock(block, cfg)
			tmpFileName := fmt.Sprintf("tmp_block_%d.txt", blockIndex)
			tmpFile, _ := os.Create(tmpFileName)
			writer := bufio.NewWriter(tmpFile)
			for _, line := range block {
				writer.WriteString(line + "\n")
			}
			writer.Flush()
			tmpFile.Close()
			tempFiles = append(tempFiles, tmpFileName)
			block = nil
			blockIndex++
		}
		
}
if len(block) > 0 {
	block = sortBlock(block, cfg)
	tmpFileName := fmt.Sprintf("tmp_block_%d.txt", blockIndex)
	tmpFile, _ := os.Create(tmpFileName)
	writer := bufio.NewWriter(tmpFile)
	for _, line := range block {
		writer.WriteString(line + "\n")
	}
	writer.Flush()
	tmpFile.Close()
	tempFiles = append(tempFiles, tmpFileName)
}
if err := scanner.Err(); err != nil {
	log.Fatal(err)
}

type fileLine struct {
	line string       
	file *os.File      
	scan *bufio.Scanner 
}

var openFiles []fileLine

for _, f := range tempFiles {
	fh, _ := os.Open(f)
	sc := bufio.NewScanner(fh)
	if sc.Scan() {
		openFiles = append(openFiles, fileLine{
			line: sc.Text(),
			file: fh,
			scan: sc,
		}) }else {
			fh.Close() 
		}
	}


	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()
	var prevLine string


	for len(openFiles) > 0 {
		minIdx := 0

	for i := 1; i < len(openFiles); i++ {
		if compareLines(openFiles[i].line, openFiles[minIdx].line, cfg) {
			minIdx = i
		}
	}

	if !cfg.IsUnique || openFiles[minIdx].line != prevLine {
		writer.WriteString(openFiles[minIdx].line + "\n") 
		prevLine = openFiles[minIdx].line                 
	}
	if openFiles[minIdx].scan.Scan() {
		openFiles[minIdx].line = openFiles[minIdx].scan.Text()
	} else {
		openFiles[minIdx].file.Close()
		openFiles = append(openFiles[:minIdx], openFiles[minIdx+1:]...)
	}
}


for _, f := range tempFiles {
	os.Remove(f)
}

}