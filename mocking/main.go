package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

func Countdown(w io.Writer) {
	for i:=3;i>=1;i--{
		fmt.Fprintf(w,"%d\n",i)
		time.Sleep(time.Second*1)
	}
	fmt.Fprintf(w,"Go!")
}
func main() {

	Countdown(os.Stdout)
}
