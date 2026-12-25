package main

import (
	"debug/dwarf"
	"debug/elf"
	"fmt"
	"os"
	"text/tabwriter"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go <elf-prog>")
		os.Exit(1)
	}

	file, err := elf.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	dw, err := file.DWARF()
	if err != nil {
		panic(err)
	}

	if err := iterateCompileUnits(dw); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func iterateCompileUnits(dw *dwarf.Data) error {
	rd := dw.Reader()

	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
	fmt.Fprintf(tw, "No.\tTag\tName\tLanguage\tStmtList\tLowPC\tRanges\n")
	defer tw.Flush()

	for idx := 0; ; idx++ {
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
		fmt.Fprintf(tw, "%d\t%s\t%v\t%v\t%v\t%v\t%v\n",
			idx,
			entry.Tag.String(),
			entry.Val(dwarf.AttrName),
			entry.Val(dwarf.AttrLanguage),
			entry.Val(dwarf.AttrStmtList),
			entry.Val(dwarf.AttrLowpc),
			entry.Val(dwarf.AttrRanges),
		)
	}
}
