package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	fieldsFlag := flag.String("f", "1", "указание номеров полей (колонок), которые нужно вывести. Номера через запятую, можно диапазоны. Например: «-f 1,3-5» — вывести 1-й и с 3-го по 5-й столбцы.")
	delimiterFlag := flag.String("d", "\t", "использовать другой разделитель (символ)")
	separatedFlag := flag.Bool("s", false, "только строки, содержащие разделитель. Если флаг указан, то строки без разделителя игнорируются (не выводятся).")
	flag.Parse()

	var f *os.File
	var err error

	if len(flag.Args()) > 0 {
		fileName := flag.Args()[0]
		f, err = os.Open(fileName)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
	} else {
		f = os.Stdin
	}
	scanner := bufio.NewScanner(f)
	// var resLines []string
	var tempCurrentLine []string
	var numberOfFields []int

	for _, val := range strings.Split(*fieldsFlag, ",") {
		parts := strings.Split(val, "-")
		if len(parts) == 2 {
			start, err1 := strconv.Atoi(parts[0])
			end, err2 := strconv.Atoi(parts[1])
			if err1 == nil && err2 == nil {
				for i := start; i <= end; i++ {
					numberOfFields = append(numberOfFields, i)
				}
			} else {
				log.Fatalf("not correct interval %s %s", val, val)
			}
		} else {
			intVal, err := strconv.Atoi(val)
			if err != nil {
				log.Fatalf("Некор поле %s", val)
			}
			numberOfFields = append(numberOfFields, intVal)
		}

	}

	for scanner.Scan() {
		if *separatedFlag && !strings.Contains(scanner.Text(), *delimiterFlag) {
			continue
		}
		currentLine := strings.Split(scanner.Text(), *delimiterFlag)
		for _, val := range numberOfFields {
			if val <= len(currentLine) {
				tempCurrentLine = append(tempCurrentLine, currentLine[val-1])
			}
		}
		fmt.Println(strings.Join(tempCurrentLine, *delimiterFlag))
		tempCurrentLine = tempCurrentLine[:0]

	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}
