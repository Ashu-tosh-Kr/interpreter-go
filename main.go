package main

import (
	"fmt"
	"os"

	"github.com/Ashu-tosh-Kr/interpreter/repl"
)

func main() {
	fmt.Printf("Repl\n")
	repl.Start(os.Stdin, os.Stdout)
}
