package main

import (
	"fmt"
	"syscall"
)

func main() {
	paths := []string{
		`D:\myproject\YashanRest\local\yasclient\bin\yascli.dll`,
		`D:\myproject\YashanRest\odbc64\yascli.dll`,
	}
	for _, p := range paths {
		dll, err := syscall.LoadDLL(p)
		fmt.Printf("%s: err=%v\n", p, err)
		if dll != nil {
			proc, err := dll.FindProc("yacConnect")
			fmt.Printf("  yacConnect: err=%v, proc=%v\n", err, proc)
			dll.Release()
		}
	}
}
