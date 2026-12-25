# godwarf_test

[《深入理解 Go 调试器》](https://github.com/hitzhangjie/golang-debugger-book) 第 8.7 节“用 Go 标准库读取 DWARF”的配套可运行示例代码。

## 目录结构

- `testdata/loop2.go`：用于生成目标 ELF 可执行文件的测试程序
- `01-read-dwarf/`：打开 ELF 文件并读取 `dwarf.Data`
- `02-compile-units/`：遍历编译单元（`DW_TAG_compile_unit`）
- `03-func-vars/`：读取编译单元中的函数定义（`DW_TAG_subprogram`）与局部变量（`DW_TAG_variable`）
- `04-line-table/`：读取行号表（`.debug_line`）并根据源文件名和行号查找对应的 PC 地址

## 运行方式

先编译测试程序为 Linux ELF 可执行文件（关闭内联与优化，保留完整调试信息）：

```bash
GOOS=linux GOARCH=amd64 go build -gcflags="all=-N -l" -o testdata/loop2 testdata/loop2.go
```

随后进入各示例目录运行：

```bash
(cd 01-read-dwarf && go run main.go ../testdata/loop2)
(cd 02-compile-units && go run main.go ../testdata/loop2)
(cd 03-func-vars && go run main.go ../testdata/loop2)
(cd 04-line-table && go run main.go ../testdata/loop2)
```
