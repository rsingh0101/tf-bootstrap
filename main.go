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

}
