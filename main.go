// Command orca-test 是一个最小可运行的演示程序，
// 用于验证仓库的构建、提交流程是否正常。
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	fmt.Printf("Hello, %s!\n", name)
	fmt.Printf("编译版本: %s\n", runtime.Version())
	fmt.Printf("运行平台: %s/%s\n", runtime.GOOS, runtime.GOARCH)
}