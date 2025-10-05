package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)
// line представляет строку с её номером относительно исходного файла.
type line struct {
	Number int
	Text   string
}

func main() {
	ctxColA := flag.Int("A", 0, "после каждой найденной строки дополнительно вывести N строк после неё (контекст)")
	ctxColB := flag.Int("B", 0, "вывести N строк до каждой найденной строки")
	ctxColC := flag.Int("C", 0, "вывести N строк контекста вокруг найденной строки (включает и до, и после; эквивалентно -A N -B N)")
	onlyCount := flag.Bool("c", false, "выводить только то количество строк, что совпадающих с шаблоном (т.е. вместо самих строк — число")
	noRegister := flag.Bool("i", false, "игнорировать регистр")
	noSearch := flag.Bool("v", false, "инвертировать фильтр: выводить строки, не содержащие шаблон")
	noRegEx := flag.Bool("F", false, "воспринимать шаблон как фиксированную строку, а не регулярное выражение (т.е. выполнять точное совпадение подстроки)")
	numLine := flag.Bool("n", false, "выводить номер строки перед каждой найденной строкой.")
	flag.Parse()

	if *ctxColC > 0 {
		*ctxColB = *ctxColC
		*ctxColA = *ctxColC
	}

	searchStr := flag.Args()[0]
	fileName := flag.Args()[1]
	f, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var resultString []line
	var history []line
	lineNumber := 0
	myScanner := bufio.NewScanner(f)

	matched := false
	var re *regexp.Regexp
	if !*noRegEx {
		re = regexp.MustCompile(searchStr)
	}

	for myScanner.Scan() {
		lineNumber++
		cuurenStr := myScanner.Text()
		if *noRegEx {
			matched = strings.Contains(cuurenStr, searchStr)
		} else {
			matched = re.MatchString(cuurenStr)
		}
		if *noSearch {
			matched = !matched
		}
		

		if *noRegister {
			cuurenStr = strings.ToLower(cuurenStr)
			searchStr = strings.ToLower(searchStr)
		}

		history = append(history, line{lineNumber, cuurenStr})

		if *ctxColB > 0 && len(history) > *ctxColB+1 {
			history = history[1:]
		}

		if matched {
			// before
			if *ctxColB > 0 {
				startIdx := len(history) - *ctxColB - 1
				if startIdx < 0 {
					startIdx = 0
				}
				// Добавляем строки до найденной
				for i := startIdx; i < len(history)-1; i++ {
					resultString = append(resultString, history[i])
				}
			}

			//FINDED
			resultString = append(resultString, line{lineNumber, cuurenStr})

			// AFTER
			if *ctxColA > 0 {
				for i := 0; i < *ctxColA; i++ {
					if myScanner.Scan() {
						nextLine := myScanner.Text()
						lineNumber++
						resultString = append(resultString, line{lineNumber, nextLine})
						history = append(history, line{lineNumber, nextLine})
						if len(history) > *ctxColB+1 {
							history = history[1:]
						} else {
							break
						}
					}
				}
			}
		}

	}
	if err := myScanner.Err(); err != nil {
		log.Fatal(err)
	}
	if *onlyCount {
		fmt.Println(len(resultString))
	} else {
		if *numLine {
			for _, val := range resultString {
				fmt.Printf("%d, %s\n", val.Number, val.Text)
			}
		} else {
			for _, val := range resultString {
				fmt.Printf("%s\n", val.Text)
			}
		}

	}

}
