// Что выведет программа?
// Объяснить работу конвейера с использованием select.

package main

import (
    "fmt"
    "math/rand"
    "time"
)

func asChan(vs ...int) <-chan int {
    c := make(chan int)
    go func() {
        for _, v := range vs {
            c <- v
            time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
        }
        close(c)
    }()
    return c
}

func merge(a, b <-chan int) <-chan int {
    c := make(chan int)
    go func() {
        for {
            select {
            case v, ok := <-a:
                if ok {
                    c <- v
                } else {
                    a = nil
                }
            case v, ok := <-b:
                if ok {
                    c <- v
                } else {
                    b = nil
                }
            }
            if a == nil && b == nil {
                close(c)
                return
            }
        }
    }()
    return c
}

func main() {
    rand.Seed(time.Now().Unix())
    a := asChan(1, 3, 5, 7)
    b := asChan(2, 4, 6, 8)
    c := merge(a, b)
    for v := range c {
        fmt.Print(v)
    }
}

// Программа выведет все числа 1,2,3,4,5,6,7,8, но порядок будет случайный, потому что генераторы отправляют данные с задержкой.
// merge реализован через бесконечный for и select, чтобы слушать несколько каналов одновременно. Когда канал закрывается, он заменяется на nil и больше не участвует в select.
//  Когда оба канала закрыты — выходной канал закрывается, и конвейер завершается