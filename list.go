package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/fatih/color"
)

type userEntry struct {
	ID     string
	Prefab string
}

type shardInfo struct {
	Name    string
	Session string
	Users   []userEntry
}

type worldInfo struct {
	Dir        string
	State      string
	Title      string
	GameMode   string
	MaxPlayers string
	PVP        string
	Shards     []shardInfo
}

type accountInfo struct {
	ID     string
	Worlds []worldInfo
	Hidden int // *_backup_* folders that are not listed
}

// iniString returns the value of "key = value" in an ini text ("" if missing).
func iniString(content, key string) string {
	re := regexp.MustCompile(`(?im)^[ \t]*` + key + `[ \t]*=[ \t]*(.*?)[ \t\r]*$`)
	if m := re.FindStringSubmatch(content); m != nil {
		return m[1]
	}
	return ""
}

// worldState describes cluster.ini as online / offline.
func worldState(ini string) string {
	lan, _ := iniBool(ini, "lan_only_cluster")
	off, _ := iniBool(ini, "offline_cluster")
	switch {
	case !lan && !off:
		return "online"
	case lan && off:
		return "offline"
	default:
		return fmt.Sprintf("mixed: lan_only_cluster=%v, offline_cluster=%v", lan, off)
	}
}

// kleiAccounts returns the numeric account folders (newest first).
func kleiAccounts(klei string) []string {
	var out []string
	for _, d := range listDirs(klei) {
		if digits.MatchString(d.Name()) {
			out = append(out, d.Name())
		}
	}
	return out
}

// scanAccount reads every world of one account folder.
func scanAccount(klei, acc string) accountInfo {
	info := accountInfo{ID: acc}
	accDir := filepath.Join(klei, acc)
	for _, d := range listDirs(accDir) {
		cDir := filepath.Join(accDir, d.Name())
		raw, err := os.ReadFile(filepath.Join(cDir, "cluster.ini"))
		if err != nil {
			continue // not a world folder
		}
		if strings.Contains(d.Name(), "_backup_") {
			info.Hidden++
			continue
		}
		ini := string(raw)
		w := worldInfo{
			Dir:        d.Name(),
			State:      worldState(ini),
			Title:      iniString(ini, "cluster_name"),
			GameMode:   iniString(ini, "game_mode"),
			MaxPlayers: iniString(ini, "max_players"),
			PVP:        iniString(ini, "pvp"),
		}
		for _, shard := range []string{"Master", "Caves"} {
			sessRoot := filepath.Join(cDir, shard, "save", "session")
			sessions := listDirs(sessRoot)
			if len(sessions) == 0 {
				if shard == "Master" {
					w.Shards = append(w.Shards, shardInfo{Name: shard})
				}
				continue
			}
			parent := filepath.Join(sessRoot, sessions[0].Name())
			sh := shardInfo{Name: shard, Session: sessions[0].Name()}
			for _, u := range listDirs(parent) {
				sh.Users = append(sh.Users, userEntry{
					ID:     u.Name(),
					Prefab: characterOf(filepath.Join(parent, u.Name())),
				})
			}
			w.Shards = append(w.Shards, sh)
		}
		info.Worlds = append(info.Worlds, w)
	}
	return info
}

func scanAll(klei string) []accountInfo {
	accounts := kleiAccounts(klei)
	if len(accounts) == 0 {
		die("No account folder (numeric, e.g. 639025068) found in %s", klei)
	}
	var out []accountInfo
	for _, a := range accounts {
		out = append(out, scanAccount(klei, a))
	}
	return out
}

func printChar(prefab string) {
	label := characterLabel(prefab)
	if prefab == "" {
		color.New(color.FgHiBlack).Println(label)
	} else {
		color.New(color.FgGreen, color.Bold).Println(label)
	}
}

// runList implements `dstt list All` and `dstt list UserId`.
func runList(all bool) {
	info("Checking Klei Documents...")
	klei := findKleiDir()
	if klei == "" {
		die("Klei Documents folder not found. Have you run Don't Starve Together at least once?")
	}
	ok("Found: %s", klei)

	head := color.New(color.FgCyan, color.Bold)
	name := color.New(color.FgWhite, color.Bold)
	dim := color.New(color.FgHiBlack)

	fmt.Println()
	dim.Println("  Copy any folder name below into dstt (newest worlds are listed first).")

	for _, acc := range scanAll(klei) {
		fmt.Println()
		head.Print("Account folder: ")
		name.Println(acc.ID)
		if len(acc.Worlds) == 0 {
			dim.Println("  (no world folders found)")
		}
		for _, w := range acc.Worlds {
			fmt.Println()
			fmt.Print("  World folder:  ")
			name.Print(w.Dir)
			fmt.Printf("   [%s]", w.State)
			if w.Title != "" {
				dim.Printf("   \"%s\"", w.Title)
			}
			fmt.Println()
			if all {
				var extra []string
				if w.GameMode != "" {
					extra = append(extra, "game_mode="+w.GameMode)
				}
				if w.MaxPlayers != "" {
					extra = append(extra, "max_players="+w.MaxPlayers)
				}
				if w.PVP != "" {
					extra = append(extra, "pvp="+w.PVP)
				}
				if len(extra) > 0 {
					dim.Printf("    %s\n", strings.Join(extra, ", "))
				}
			}
			for _, sh := range w.Shards {
				if sh.Session == "" {
					dim.Printf("    %s: no session yet (start the world once and save).\n", sh.Name)
					continue
				}
				if all {
					fmt.Printf("    %s ", sh.Name)
					dim.Printf("(session %s):\n", sh.Session)
				} else {
					fmt.Printf("    %s:\n", sh.Name)
				}
				if len(sh.Users) == 0 {
					dim.Println("      (no user-id folder yet)")
				}
				for _, u := range sh.Users {
					fmt.Print("      User ID folder:  ")
					name.Print(u.ID)
					fmt.Print("   ->   ")
					printChar(u.Prefab)
				}
			}
		}
		if all && acc.Hidden > 0 {
			fmt.Println()
			dim.Printf("  (%d *_backup_* folder(s) not listed)\n", acc.Hidden)
		}
	}
	fmt.Println()
}
