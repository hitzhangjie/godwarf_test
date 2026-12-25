# godwarf_test

[《深入理解 Go 调试器》](https://github.com/hitzhangjie/golang-debugger-book) 第 8.7 节“用 Go 标准库读取 DWARF”的配套可运行示例代码。

## 目录结构

- `testdata/demo.go`：用于生成目标 ELF 可执行文件的测试程序
- `01-read-dwarf/`：打开 ELF 文件并读取 `dwarf.Data`
- `02-compile-units/`：遍历编译单元（`DW_TAG_compile_unit`）
- `03-func-vars/`：读取编译单元中的函数定义（`DW_TAG_subprogram`）与局部变量（`DW_TAG_variable`）
- `04-line-table/`：读取行号表（`.debug_line`），支持 `file:lineno -> PC` 正向查找与 `0xPC -> 函数名 + 源文件:行号` 反向查找

## 运行方式

先编译测试程序为 Linux ELF 可执行文件（关闭内联与优化，保留完整调试信息）：

```bash
GOOS=linux GOARCH=amd64 go build -gcflags="all=-N -l" -o testdata/demo testdata/demo.go
```

随后进入各示例目录运行：

```bash
(cd 01-read-dwarf && go run main.go ../testdata/demo)
(cd 02-compile-units && go run main.go ../testdata/demo)
(cd 03-func-vars && go run main.go ../testdata/demo)

# 正向查找（file:lineno -> PC，并自动对 PC 与 PC+1 做反向查找）
(cd 04-line-table && go run main.go ../testdata/demo testdata/demo.go:10)

# 反向查找（0xPC -> 所属函数 + 源文件:行号）
(cd 04-line-table && go run main.go ../testdata/demo 0x4bce32)
```
