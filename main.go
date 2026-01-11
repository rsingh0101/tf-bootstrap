<<<<<<< HEAD
package main

import "os"

func showHelp() {
	options := cliOptions()
	println("Available CLI Options:")
	for option, description := range options {
		println("--" + option + ": " + description)
	}
}
func main() {
	arguments := os.Args
	switch arguments[1] {
	case "help":
		showHelp()
	case "version":
		println("Version 1.0.0")
	default:
		println("Run with --help to see available options.")
	}

=======
/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package main

import "github.com/rsingh0101/tf-bootstrap/cmd"

func main() {
	cmd.Execute()
>>>>>>> development
}
