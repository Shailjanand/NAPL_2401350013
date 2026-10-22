package main

import (
	"fmt"
	"strconv"
)

func main() {
	v, err := strconv.Atoi("42")
	if err != nil {
		fmt.Println("bad input:", err)
		return
	}
	fmt.Println(v)
}
