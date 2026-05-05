package main
import (
	"fmt"
	"golang.org/x/example/hello/reverse"
)
 func main() {
	fmt.Println("hellO ➡", reverse.String("hellO"))
	fmt.Println("24601 ➡", reverse.Int(24601))
 }