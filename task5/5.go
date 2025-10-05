// Что выведет программа?

// Объяснить вывод программы.

package main

type customError struct {
  msg string
}

func (e *customError) Error() string {
  return e.msg
}

func test() *customError {
  // ... do something
  return nil
}

func main() {
  var err error
  err = test()
  if err != nil {
    println("error")
    return
  }
  println("ok")
}

// test() возвращает nil указатель типа *customError. Когда он присваивается переменной интерфейсного типа error,
//  интерфейс получает динамический тип *customError и значение nil. Такой интерфейс уже не равен nil, потому что у него есть тип.
//   Поэтому проверка err != nil выполняется, и программа печатает error.