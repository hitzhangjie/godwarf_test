package main

import (
	"debug/dwarf"
	"debug/elf"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type CompileUnit struct {
	Source []string
	Lines  []*dwarf.LineEntry
}

var compileUnits []*CompileUnit

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go <elf-prog> [file-suffix] [line]")
		os.Exit(1)
	}
	prog := os.Args[1]
	targetFile := "testdata/loop2.go"
	targetLine := 10
	if len(os.Args) >= 3 {
		targetFile = os.Args[2]
	}
	if len(os.Args) >= 4 {
		n, err := strconv.Atoi(os.Args[3])
		if err != nil {
			panic(err)
		}
		targetLine = n
	}

	file, err := elf.Open(prog)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	dw, err := file.DWARF()
	if err != nil {
		panic(err)
	}

	if err := parseLineTables(dw); err != nil {
		panic(err)
	}

	pc, err := find(targetFile, targetLine)
	if err != nil {
		panic(err)
	}
	fmt.Printf("found pc for %s:%d -> %#x\n", targetFile, targetLine, pc)
}

func parseLineTables(dw *dwarf.Data) error {
	rd := dw.Reader()

	for {
		entry, err := rd.Next()
		if err != nil {
			return fmt.Errorf("iterate entry error: %w", err)
		}
		if entry == nil {
			return nil
		}
		if entry.Tag != dwarf.TagCompileUnit {
			continue
		}

		lrd, err := dw.LineReader(entry)
		if err != nil {
			return err
		}
		if lrd == nil {
			continue
		}

		cu := &CompileUnit{}
		for _, f := range lrd.Files() {
			if f != nil {
				cu.Source = append(cu.Source, f.Name)
			}
		}
		for {
			var e dwarf.LineEntry
			err := lrd.Next(&e)
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			cu.Lines = append(cu.Lines, &e)
		}
		compileUnits = append(compileUnits, cu)
	}
}

func find(fileSuffix string, lineno int) (uint64, error) {
	for _, cu := range compileUnits {
		for _, e := range cu.Lines {
			if e.File == nil || !strings.HasSuffix(e.File.Name, fileSuffix) {
				continue
			}
			if e.Line != lineno {
				continue
			}
			if !e.IsStmt {
				continue
			}
			return e.Address, nil
		}
	}
	return 0, errors.New("not found")
}
