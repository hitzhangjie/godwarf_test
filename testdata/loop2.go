package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	pid := os.Getpid()
	for {
		fmt.Println("main.main pid:", pid)
		time.Sleep(time.Second * 3)
	}
}
