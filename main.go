package main

import (
	"fmt"
	"os"
	"strings"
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
	case "--update", "-update", "update":
		if len(args) > 1 {
			fail("Unknown argument: %s", args[1])
			usage()
			os.Exit(1)
		}
		manualUpdate()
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
	case "list":
		// dstt list All | dstt list UserId
		if len(args) != 2 || !(isWord(args[1], "all") || isUserIDArg(args[1])) {
			usage()
			os.Exit(1)
		}
		banner()
		cleanupOld()
		selfUpdate(args)
		runList(isWord(args[1], "all"))
	case "change":
		// dstt change UserId <Cluster_1> <OldUserId> <NewUserId> [--dry-run]
		if len(args) < 2 || !isUserIDArg(args[1]) {
			usage()
			os.Exit(1)
		}
		dry := false
		var pos []string
		for _, a := range args[2:] {
			if a == "--dry-run" {
				dry = true
			} else if strings.HasPrefix(a, "--") {
				fail("Unknown flag: %s", a)
				usage()
				os.Exit(1)
			} else {
				pos = append(pos, a)
			}
		}
		if len(pos) != 3 {
			fail("Expected 3 values: <world folder> <old user id> <new user id>")
			usage()
			os.Exit(1)
		}
		banner()
		cleanupOld()
		selfUpdate(args)
		runChangeUserID(pos[0], pos[1], pos[2], dry)
	default:
		fail("Unknown command: %s", args[0])
		usage()
		os.Exit(1)
	}
}

func isWord(a, w string) bool { return strings.EqualFold(a, w) }

// isUserIDArg accepts UserId, userid, user-id, user_id, userids ...
func isUserIDArg(a string) bool {
	a = strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(a))
	return a == "userid" || a == "userids"
}
