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
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go <elf-prog> <file:lineno|0xPC>")
		os.Exit(1)
	}
	prog := os.Args[1]
	loc := os.Args[2]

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

	// 地址格式 0x...：反向查找 pc -> 函数名 + 源文件:行号
	if strings.HasPrefix(loc, "0x") || strings.HasPrefix(loc, "0X") {
		pc, err := strconv.ParseUint(loc[2:], 16, 64)
		if err != nil {
			panic(err)
		}
		if err := printLocationByPC(dw, pc, ""); err != nil {
			panic(err)
		}
		return
	}

	// file:lineno：正向查找 file:line -> pc，
	// 再拿查到的 pc 以及函数体内部的 pc+1 做反向查找
	targetFile, lineno, err := parseFileLine(loc)
	if err != nil {
		panic(err)
	}
	pc, err := findPC(targetFile, lineno)
	if err != nil {
		panic(err)
	}
	fmt.Printf("[file:line -> pc] %s:%d -> %#x\n\n", targetFile, lineno, pc)

	if err := printLocationByPC(dw, pc, ""); err != nil {
		panic(err)
	}
	if err := printLocationByPC(dw, pc+1, "pc+1，位于函数体内部"); err != nil {
		panic(err)
	}
}

func parseFileLine(loc string) (string, int, error) {
	i := strings.LastIndex(loc, ":")
	if i <= 0 || i == len(loc)-1 {
		return "", 0, fmt.Errorf("want file:lineno or 0xPC, got %q", loc)
	}
	lineno, err := strconv.Atoi(loc[i+1:])
	if err != nil {
		return "", 0, err
	}
	return loc[:i], lineno, nil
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

// findPC 正向查找：根据源文件名后缀和行号，查找对应的 PC 地址
func findPC(fileSuffix string, lineno int) (uint64, error) {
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

// findFuncByPC 遍历 .debug_info 中的 DW_TAG_subprogram，找出地址范围覆盖 pc 的函数。
// 地址范围交给 dw.Ranges(entry) 统一处理：它同时覆盖
// DW_AT_low_pc/DW_AT_high_pc（high_pc 可以是绝对地址或相对偏移）以及 DW_AT_ranges。
func findFuncByPC(dw *dwarf.Data, pc uint64) (string, [][2]uint64, error) {
	rd := dw.Reader()

	var (
		funcName   string
		funcRanges [][2]uint64
		inlineName string
		inlineRngs [][2]uint64
		inlineSize = ^uint64(0)
	)

	for {
		entry, err := rd.Next()
		if err != nil {
			return "", nil, fmt.Errorf("iterate entry error: %w", err)
		}
		if entry == nil {
			break
		}
		if entry.Tag != dwarf.TagSubprogram && entry.Tag != dwarf.TagInlinedSubroutine {
			continue
		}

		ranges, err := dw.Ranges(entry)
		if err != nil {
			return "", nil, err
		}
		for _, r := range ranges {
			if !(r[0] <= pc && pc < r[1]) {
				continue
			}
			if entry.Tag == dwarf.TagSubprogram {
				funcName, _ = entry.Val(dwarf.AttrName).(string)
				funcRanges = ranges
			} else if size := r[1] - r[0]; size < inlineSize {
				inlineName = entryName(dw, entry)
				inlineRngs = ranges
				inlineSize = size
			}
			break
		}
	}

	if inlineName != "" {
		return inlineName + " (inlined into " + funcName + ")", inlineRngs, nil
	}
	if funcName != "" {
		return funcName, funcRanges, nil
	}
	return "", nil, fmt.Errorf("no function covers pc %#x", pc)
}

// entryName 读取 DIE 的 DW_AT_name；内联函数实例自身可能没有名字，
// 这时通过 DW_AT_abstract_origin 找到其抽象定义，再读取名字
func entryName(dw *dwarf.Data, entry *dwarf.Entry) string {
	if name, ok := entry.Val(dwarf.AttrName).(string); ok {
		return name
	}
	off, ok := entry.Val(dwarf.AttrAbstractOrigin).(dwarf.Offset)
	if !ok {
		return "<unknown>"
	}
	rd := dw.Reader()
	rd.Seek(off)
	origin, err := rd.Next()
	if err != nil || origin == nil {
		return "<unknown>"
	}
	if name, ok := origin.Val(dwarf.AttrName).(string); ok {
		return name
	}
	return "<unknown>"
}

// findLineByPC 反向查找：根据 PC 在行号表中查找对应的源文件和行号。
func findLineByPC(pc uint64) (file string, line int, start uint64, err error) {
	for _, cu := range compileUnits {
		var best *dwarf.LineEntry
		for _, e := range cu.Lines {
			if e.EndSequence {
				// 一个序列结束：如果 pc 落在 best 与序列结束地址之间，best 就是答案
				if best != nil && pc < e.Address {
					if best.File == nil {
						return "", 0, 0, errors.New("line entry has no file")
					}
					return best.File.Name, best.Line, best.Address, nil
				}
				best = nil
				continue
			}
			if e.Address <= pc {
				best = e
			}
		}
	}
	return "", 0, 0, fmt.Errorf("no line entry covers pc %#x", pc)
}

// printLocationByPC 反向查找：根据 PC 查找所属函数以及源文件:行号。
// 函数名从 .debug_info 的 DW_TAG_subprogram 读取，行号从 .debug_line 读取。
func printLocationByPC(dw *dwarf.Data, pc uint64, note string) error {
	if note != "" {
		note = "（" + note + "）"
	}
	fmt.Printf("[pc -> func + file:line] pc=%#x%s\n", pc, note)

	fn, ranges, err := findFuncByPC(dw, pc)
	if err != nil {
		return err
	}
	var parts []string
	for _, r := range ranges {
		parts = append(parts, fmt.Sprintf("[%#x, %#x)", r[0], r[1]))
	}
	fmt.Printf("  func: %s %s\n", fn, strings.Join(parts, " "))

	file, line, start, err := findLineByPC(pc)
	if err != nil {
		return err
	}
	fmt.Printf("  line: %s:%d (行号表记录起始地址 %#x)\n\n", file, line, start)
	return nil
}
