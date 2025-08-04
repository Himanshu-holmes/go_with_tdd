package main

import (
	"fmt"
	"io"
	"os"
	"time"
)
type Sleeper interface {
	Sleep()
}
type SpySleeper struct {
	Calls int
}
type DefaultSleeper struct{}
func(d *DefaultSleeper)Sleep(){
	time.Sleep(1*time.Second)
}
func (s *SpySleeper)Sleep(){
	s.Calls++
}

func Countdown(out io.Writer,sleeper Sleeper) {
	for i:=3;i>=1;i--{
		fmt.Fprintf(out,"%d\n",i)
		sleeper.Sleep()
	}
	fmt.Fprintf(out,"Go!")
}
func main() {
   sleeper := &DefaultSleeper{}
	Countdown(os.Stdout,sleeper)
}
