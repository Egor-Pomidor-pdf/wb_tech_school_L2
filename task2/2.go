package main

import "fmt"

func test() (x int) {
  defer func() {
    x++
  }()
  x = 1
  return
}

func anotherTest() int {
  var x int
  defer func() {
    x++
  }()
  x = 1
  return x
}

func main() {
  fmt.Println(test())
  fmt.Println(anotherTest())
}

// Что выведет программа?

// Объяснить порядок выполнения defer функций и итоговый вывод.

// В test() используется именованный возвращаемый параметр, поэтому defer изменяет именно то значение, которое будет возвращено
// В anotherTest() возвращается копия значения переменной x, и defer изменяет оригинальную переменную уже после того, как значение было скопировано для возврата