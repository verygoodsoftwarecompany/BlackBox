package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("BlackBox - Main Repository")
	fmt.Println("Version: 0.1.0")
	
	if len(os.Args) > 1 {
		command := os.Args[1]
		switch command {
		case "version":
			fmt.Println("BlackBox v0.1.0")
		case "help":
			printHelp()
		default:
			fmt.Printf("Unknown command: %s\n", command)
			printHelp()
			os.Exit(1)
		}
	} else {
		printHelp()
	}
}

func printHelp() {
	fmt.Println("\nUsage: blackbox [command]")
	fmt.Println("\nCommands:")
	fmt.Println("  version    Display version information")
	fmt.Println("  help       Display this help message")
}
