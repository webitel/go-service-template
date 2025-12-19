package main

import (
	"fmt"

	"github.com/webitel/go-service-template/cmd"
)

func main() {
	if err := cmd.Run(); err != nil {
		fmt.Println(err.Error())
		return
	}
}
