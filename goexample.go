package main
import "fmt"

func recursive(n int) {
    if n == 0 {
        return
    }
    fmt.Println("Current n:", n)
    recursive(n - 1)
}

func main() {
    go recursive(100000)
    fmt.Scanln()
}