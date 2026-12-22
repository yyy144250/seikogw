//go:build !desktop

package main

// cli_main.go 是命令行程序入口。桌面构建不会编译这个文件。

func main() { cliMain() }
