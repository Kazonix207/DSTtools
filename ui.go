package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
)

var reader = bufio.NewReader(os.Stdin)

func info(f string, a ...any)   { color.New(color.FgCyan).Printf("[INFO] "+f+"\n", a...) }
func ok(f string, a ...any)     { color.New(color.FgGreen).Printf("[ OK ] "+f+"\n", a...) }
func warn(f string, a ...any)   { color.New(color.FgYellow).Printf("[WARN] "+f+"\n", a...) }
func fail(f string, a ...any)   { color.New(color.FgRed).Printf("[FAIL] "+f+"\n", a...) }
func dryMsg(f string, a ...any) { color.New(color.FgMagenta).Printf("[DRY ] "+f+"\n", a...) }

func die(f string, a ...any) {
	fail(f, a...)
	os.Exit(1)
}

func ask(q string) string {
	color.New(color.FgWhite, color.Bold).Print(q + " ")
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func banner() {
	color.New(color.FgMagenta, color.Bold).Printf("\n  Don't Starve Together Tools (dstt) v%s\n\n", Version)
}

func usage() {
	banner()
	fmt.Println("Usage:")
	fmt.Println("  dstt convert online [--dry-run]    Convert an offline world to an online world")
	fmt.Println("  dstt convert offline [--dry-run]   Convert an online world to an offline world")
	fmt.Println("  dstt list All                      List all worlds with all their information")
	fmt.Println("  dstt list UserId                   List all user-id folders and the character in each")
	fmt.Println("  dstt change UserId <Cluster_1> <OldUserId> <NewUserId> [--dry-run]")
	fmt.Println("                                     Rename a user-id folder inside a world (backup is created)")
	fmt.Println("  dstt --update                      Check GitHub and update dstt now")
	fmt.Println("  dstt version                       Show version")
	fmt.Println("  dstt help                          Show this help")
	fmt.Println()
	fmt.Println("  --dry-run  Show what would change without modifying any file")
}
