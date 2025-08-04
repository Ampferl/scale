package utils

import "fmt"

func PrintHelp() {
	fmt.Println("usage: go run main.go <command>")
	fmt.Println("\ncommands:")
	fmt.Println("\t push\t Push command to the queue")
	fmt.Println("\t pop\t Pop command from the queue")
}
