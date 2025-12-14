package main

func cliOptions() map[string]string {
	return map[string]string{
		"help":    "Show help information",
		"version": "Show version information",
		"config":  "Path to configuration file",
		"verbose": "Enable verbose output",
		"output":  "Specify output file",
	}
}
