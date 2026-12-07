package main

import (
	"fmt"
	"os"
)

// Version is set at build time: -ldflags "-X main.Version=1.0.0"
var Version = "dev"

// Change this to your GitHub "user/repo"
const repo = "Kazonix207/DSTtools"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		return
	}

	switch args[0] {
	case "version", "-v", "--version":
		fmt.Println("dstt", Version)
	case "help", "-h", "--help":
		usage()
	case "convert":
		if len(args) >= 2 && (args[1] == "online" || args[1] == "offline") {
			dry := false
			for _, a := range args[2:] {
				if a == "--dry-run" {
					dry = true
				} else {
					fail("Unknown flag: %s", a)
					usage()
					os.Exit(1)
				}
			}
			banner()
			cleanupOld()
			selfUpdate(args) // never blocks the user; only warns on failure
			runConvert(args[1] == "online", dry)
			return
		}
		usage()
	default:
		fail("Unknown command: %s", args[0])
		usage()
		os.Exit(1)
	}
}
