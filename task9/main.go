package main

import (
	"errors"
	"fmt"
	"strings"
)

func unPackingString(s string) (string, error) {
	if s == "" {
		return  s, nil
	}
	numbers := "0123456789"
	resultString := ""
	runes := []rune(s)
	escaped := false
	if (runes[0] >= '0' && runes[0] <= '9') {
		return "", errors.New("некорректная строка, т.к. в строке только цифры/строка начинается с цифры")
	}
	for i, r := range runes {
		if (i != len(runes)-1 && runes[i+1] == '0') || r == '0' {
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if strings.Contains(numbers, string(r)) && !escaped{
			resultString += strings.Repeat(string(runes[i-1]), int(r - '0') - 1)
			escaped = false
			continue
		}
		escaped = false
		resultString += string(r)
	}	
	return resultString, nil
}

func main() {
	var strFrom string
	fmt.Scan(&strFrom)
	res, err := unPackingString(strFrom)
	if err != nil {
		fmt.Println("Ошибка", err)
	}
	fmt.Println(res)

}
