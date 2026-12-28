package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yyy144250/seikogw/internal/trace"
)

func main() {
	if runApp(os.Args[1:]) {
		return
	}
	asJSON := flag.Bool("json", false, "输出 JSON 分析结果")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "seiko-trace [-json] [路径摘要.json] · 默认从标准输入读取")
		fmt.Fprintln(os.Stderr, "应用采集 · seiko-trace init | price | serve | report | show （子命令加 -h 查看用法）")
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	var input io.Reader = os.Stdin
	if flag.NArg() == 1 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "无法打开摘要")
			os.Exit(2)
		}
		defer f.Close()
		input = f
	}
	report, err := trace.Inspect(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	} else {
		fmt.Println("SeikoTrace · 本机入口档位", report.Inbound)
		for i, a := range report.Attempts {
			kind := "出站"
			if a.Fallback {
				kind = "协议回退"
			} else if a.Relay {
				kind = "交给远端"
			}
			status := fmt.Sprintf("HTTP %d", a.Status)
			if a.Status == 0 {
				status = "未收到响应"
			}
			fmt.Printf("%d · %s · %s · %s · %s\n", i+1, kind, a.Protocol, a.Effort, status)
		}
		if report.FirstChange != 0 {
			fmt.Printf("首次观测到与入口不同的档位 · 第 %d 次尝试\n", report.FirstChange)
		}
		if report.Incomplete {
			fmt.Println("证据不完整，请在实际出口核对。")
		}
		fmt.Println("本机字段无法证明上游实际推理强度。")
	}
	if report.FirstChange != 0 {
		os.Exit(1)
	}
	if report.Incomplete {
		os.Exit(3)
	}
}
