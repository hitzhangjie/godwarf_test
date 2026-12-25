package main

import (
	"debug/elf"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go <elf-prog>")
		os.Exit(1)
	}
	prog := os.Args[1]

	file, err := elf.Open(prog)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	_, err = file.DWARF()
	if err != nil {
		panic(err)
	}
	fmt.Println("read dwarf ok")
}
