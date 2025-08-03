package di

import (
	"bytes"
	"os"
	"testing"
)

func TestGreet(t *testing.T){
	t.Run("using bytes",func(t *testing.T) {
		buffer := bytes.Buffer{}
		Greet(&buffer,"Chris")
		got := buffer.String()
		want := "Hello, Chris"
	
		if got != want {
			t.Errorf("got %q want %q",got,want)
		}
	})
	t.Run("using stdout",func(t *testing.T) {
	  Greet(os.Stdout,"Chris")
	
	})
}