package main

import (
	"debug/dwarf"
	"debug/elf"
	"fmt"
	"os"
)

// Variable 函数局部变量信息
type Variable struct {
	Name string
}

// Function 函数信息，包括函数名、定义的源文件、包含的变量
type Function struct {
	Name      string
	DeclFile  string
	Variables []*Variable
}

// CompileUnit 编译单元，包括一系列源文件、函数定义
type CompileUnit struct {
	Files []*dwarf.LineFile
	Funcs []*Function
}

var compileUnits []*CompileUnit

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

	if err := parseDwarf(dw); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseDwarf(dw *dwarf.Data) error {
	rd := dw.Reader()

	var curCompileUnit *CompileUnit
	var curFunction *Function

	for {
		entry, err := rd.Next()
		if err != nil {
			return fmt.Errorf("iterate entry error: %w", err)
		}
		if entry == nil {
			return nil
		}

		switch entry.Tag {
		case dwarf.TagCompileUnit:
			cu := &CompileUnit{}
			curCompileUnit = cu
			curFunction = nil

			lrd, err := dw.LineReader(entry)
			if err != nil {
				return err
			}
			if lrd != nil {
				cu.Files = lrd.Files()
			}
			compileUnits = append(compileUnits, cu)

		case dwarf.TagSubprogram:
			if curCompileUnit == nil {
				continue
			}
			name, _ := entry.Val(dwarf.AttrName).(string)
			declFile := ""
			if idx, ok := entry.Val(dwarf.AttrDeclFile).(int64); ok && idx >= 0 && int(idx) < len(curCompileUnit.Files) && curCompileUnit.Files[idx] != nil {
				declFile = curCompileUnit.Files[idx].Name
			}
			fn := &Function{
				Name:     name,
				DeclFile: declFile,
			}
			curFunction = fn
			curCompileUnit.Funcs = append(curCompileUnit.Funcs, fn)

			if fn.Name == "main.main" {
				printEntry(entry)
				fmt.Printf("main.main is defined in %s\n\n", fn.DeclFile)
			}

		case dwarf.TagVariable:
			if curFunction == nil {
				continue
			}
			name, _ := entry.Val(dwarf.AttrName).(string)
			variable := &Variable{Name: name}
			curFunction.Variables = append(curFunction.Variables, variable)

			if curFunction.Name == "main.main" {
				printEntry(entry)
			}
		}
	}
}

func printEntry(entry *dwarf.Entry) {
	fmt.Println("children:", entry.Children)
	fmt.Println("offset:", entry.Offset)
	fmt.Println("tag:", entry.Tag.String())
	for _, f := range entry.Field {
		fmt.Println("attr:", f.Attr, f.Val, f.Class)
	}
}
