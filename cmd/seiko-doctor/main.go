// seiko-doctor performs a local synthetic check, without loading user settings.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/server"
)

func main() {
	asJSON := flag.Bool("json", false, "输出 JSON 检查结果")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	checks := append(doctor.Run(server.NewIsolated), doctor.StreamChecks(server.NewObserved)...)
	failed := false
	if !*asJSON {
		fmt.Println("SeikoDoctor · 内置网关自检 · 仅模拟，未访问外部模型")
	}
	for _, c := range checks {
		mark := "通过"
		if !c.Passed {
			mark = "失败"
			failed = true
		}
		if !*asJSON {
			fmt.Println(mark, c.Name, c.Hint)
		}
	}
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(checks); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if failed {
		os.Exit(1)
	}
}
