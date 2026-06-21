package main

import (
	"fmt"
	"time"
)

func ping() {
	time.Sleep(2 * time.Second)
	fmt.Println("ping")
}

func pong() {
	time.Sleep(2 * time.Second)

	fmt.Println("pong")
}

func main() {
	fmt.Println("Starting process")
	go ping()
	go pong()

	time.Sleep(3 * time.Second)

}
