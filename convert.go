package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

var digits = regexp.MustCompile(`^\d+$`)
var onlineRe = regexp.MustCompile(`online_mode\s*=\s*(true|false)`)

func findKleiDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	var c []string
	switch runtime.GOOS {
	case "windows":
		if od := os.Getenv("OneDrive"); od != "" {
			c = append(c, filepath.Join(od, "Documents", "Klei", "DoNotStarveTogether"))
		}
		c = append(c,
			filepath.Join(home, "Documents", "Klei", "DoNotStarveTogether"),
			filepath.Join(home, "OneDrive", "Documents", "Klei", "DoNotStarveTogether"))
	case "darwin":
		c = append(c, filepath.Join(home, "Documents", "Klei", "DoNotStarveTogether"))
	default:
		c = append(c,
			filepath.Join(home, ".klei", "DoNotStarveTogether"),
			filepath.Join(home, "Documents", "Klei", "DoNotStarveTogether"))
	}
	for _, p := range c {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

// listDirs returns sub-directories sorted by modification time (newest first).
func listDirs(path string) []os.DirEntry {
	es, _ := os.ReadDir(path)
	var out []os.DirEntry
	for _, e := range es {
		if e.IsDir() {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := out[i].Info()
		b, _ := out[j].Info()
		return a.ModTime().After(b.ModTime())
	})
	return out
}

func iniBool(content, key string) (val, found bool) {
	re := regexp.MustCompile(`(?im)^[ \t]*` + key + `[ \t]*=[ \t]*(true|false)`)
	m := re.FindStringSubmatch(content)
	if m == nil {
		return false, false
	}
	return strings.ToLower(m[1]) == "true", true
}

// iniSet replaces the key's value, or adds the key under [NETWORK] if missing.
func iniSet(content, key string, v bool) string {
	val := strconv.FormatBool(v)
	re := regexp.MustCompile(`(?im)^([ \t]*` + key + `[ \t]*=[ \t]*)(true|false)([ \t\r]*)$`)
	if re.MatchString(content) {
		return re.ReplaceAllString(content, "${1}"+val+"${3}")
	}
	nl := "\n"
	if strings.Contains(content, "\r\n") {
		nl = "\r\n"
	}
	line := key + " = " + val
	sec := regexp.MustCompile(`(?im)^[ \t]*\[NETWORK\][ \t\r]*$`)
	if loc := sec.FindStringIndex(content); loc != nil {
		return content[:loc[1]] + nl + line + content[loc[1]:]
	}
	return strings.TrimRight(content, "\r\n") + nl + nl + "[NETWORK]" + nl + line + nl
}

func validName(n string) bool {
	return n != "" && n != "." && n != ".." && filepath.Base(n) == n
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(p string, st os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if st.IsDir() {
			return os.MkdirAll(t, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(t)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

// apply runs fn, or only prints what it would do when dry is true.
func apply(dry bool, desc string, fn func() error) {
	if dry {
		dryMsg("Would %s", desc)
		return
	}
	if err := fn(); err != nil {
		die("Failed to %s: %v", desc, err)
	}
	ok("Done: %s", desc)
}

// sessionUserFolder finds <cluster>/<shard>/save/session/<sessionID>/<userFolder>
func sessionUserFolder(cluster, shard string) (parent, name string, err error) {
	root := filepath.Join(cluster, shard, "save", "session")
	sessions := listDirs(root)
	if len(sessions) == 0 {
		return "", "", fmt.Errorf("no session folder in %s", root)
	}
	parent = filepath.Join(root, sessions[0].Name())
	users := listDirs(parent)
	if len(users) == 0 {
		return "", "", fmt.Errorf("no save folder in %s", parent)
	}
	if len(users) == 1 {
		return parent, users[0].Name(), nil
	}
	warn("Multiple folders found in %s:", parent)
	for i, u := range users {
		fmt.Printf("  %d) %s  ->  %s\n", i+1, u.Name(), characterLabel(characterOf(filepath.Join(parent, u.Name()))))
	}
	n, _ := strconv.Atoi(ask("Choose number:"))
	if n < 1 || n > len(users) {
		return "", "", fmt.Errorf("invalid choice")
	}
	return parent, users[n-1].Name(), nil
}

type shardPlan struct {
	shard     string
	indexPath string
	indexRaw  string
	parent    string // session/<id> of the world being converted
	user      string // current save folder name
	refUser   string // save folder name in the reference world
}

func runConvert(toOnline, dry bool) {
	target := "offline"
	if toOnline {
		target = "online"
	}
	if dry {
		dryMsg("Dry-run mode: no file will be changed.")
	}

	info("Checking Klei Documents...")
	klei := findKleiDir()
	if klei == "" {
		die("Klei Documents folder not found. Have you run Don't Starve Together at least once?")
	}
	ok("Found: %s", klei)

	// Account folder
	var accounts []string
	for _, d := range listDirs(klei) {
		if digits.MatchString(d.Name()) {
			accounts = append(accounts, d.Name())
		}
	}
	var account string
	switch len(accounts) {
	case 0:
		die("No account folder (numeric, e.g. 639025068) found in %s", klei)
	case 1:
		account = accounts[0]
		ok("Account folder: %s", account)
	default:
		info("Multiple account folders found:")
		for i, a := range accounts {
			fmt.Printf("  %d) %s\n", i+1, a)
		}
		n, _ := strconv.Atoi(ask("Choose number:"))
		if n < 1 || n > len(accounts) {
			die("Invalid choice.")
		}
		account = accounts[n-1]
	}
	accDir := filepath.Join(klei, account)

	fmt.Println()
	warn("Please make a backup of your world first. This method works, but a backup is always safer.")
	warn("(dstt will also create an automatic backup next to your world.)")
	fmt.Println()

	info("In game: Manage World -> Open World Folder, then copy the name of the world folder.")
	info("Tip: run 'dstt list All' to list all world / user-id folder names with their character.")
	srcName := ask("World folder name to convert (e.g. Cluster_1):")
	if !validName(srcName) {
		die("Invalid folder name.")
	}
	srcDir := filepath.Join(accDir, srcName)
	iniPath := filepath.Join(srcDir, "cluster.ini")
	raw, err := os.ReadFile(iniPath)
	if err != nil {
		die("Cannot read %s (%v)", iniPath, err)
	}
	ini := string(raw)

	lan, _ := iniBool(ini, "lan_only_cluster")
	off, _ := iniBool(ini, "offline_cluster")
	if toOnline && !lan && !off {
		ok("This world is already a normal online world. No conversion needed.")
		return
	}
	if !toOnline && lan && off {
		ok("This world is already an offline world. No conversion needed.")
		return
	}
	info("Current state: lan_only_cluster=%v, offline_cluster=%v.", lan, off)

	// Collect shards (Master is required, Caves is optional)
	var plans []shardPlan
	for _, s := range []string{"Master", "Caves"} {
		p := filepath.Join(srcDir, s, "save", "shardindex")
		b, err := os.ReadFile(p)
		if err != nil || !onlineRe.Match(b) {
			if s == "Master" {
				die("Cannot read online_mode from %s", p)
			}
			continue
		}
		plans = append(plans, shardPlan{shard: s, indexPath: p, indexRaw: string(b)})
	}
	if len(plans) > 1 {
		info("Caves shard detected, it will be converted too.")
	}

	fmt.Println()
	if toOnline {
		info("Now create a NEW ONLINE world in game with the SAME character, save it, and exit.")
	} else {
		info("Now create a NEW OFFLINE world in game with the SAME character, save it, and exit.")
	}
	refName := ask(fmt.Sprintf("%s world folder name (e.g. Cluster_2):", strings.Title(target)))
	if !validName(refName) || refName == srcName {
		die("Invalid folder name.")
	}
	refDir := filepath.Join(accDir, refName)
	if _, err := os.Stat(refDir); err != nil {
		die("Folder not found: %s", refDir)
	}

	// Find save folders in both worlds
	var ready []shardPlan
	for _, pl := range plans {
		parent, user, e1 := sessionUserFolder(srcDir, pl.shard)
		refParent, refUser, e2 := sessionUserFolder(refDir, pl.shard)
		if e1 != nil || e2 != nil {
			msg := e1
			if msg == nil {
				msg = e2
			}
			if pl.shard == "Master" {
				die("%v", msg)
			}
			warn("Skipping Caves: %v", msg)
			continue
		}
		pl.parent, pl.user, pl.refUser = parent, user, refUser
		char := characterOf(filepath.Join(parent, user))
		refChar := characterOf(filepath.Join(refParent, refUser))
		ok("%s: %s (%s) -> %s (%s)", pl.shard, user, characterLabel(char), refUser, characterLabel(refChar))
		if char != "" && refChar != "" && char != refChar {
			warn("%s: the two worlds use different characters (%s vs %s). Use the SAME character in both.",
				pl.shard, characterLabel(char), characterLabel(refChar))
		}
		ready = append(ready, pl)
	}
	plans = ready

	// Backup
	backup := filepath.Join(accDir, srcName+"_backup_"+time.Now().Format("20060102_150405"))
	apply(dry, "create backup "+backup, func() error { return copyDir(srcDir, backup) })

	// 1) cluster.ini
	apply(dry, fmt.Sprintf("set lan_only_cluster=%v and offline_cluster=%v in cluster.ini", !toOnline, !toOnline), func() error {
		out := iniSet(ini, "lan_only_cluster", !toOnline)
		out = iniSet(out, "offline_cluster", !toOnline)
		return os.WriteFile(iniPath, []byte(out), 0o644)
	})

	for _, pl := range plans {
		// 2) shardindex
		cur := onlineRe.FindStringSubmatch(pl.indexRaw)[1] == "true"
		if cur == toOnline {
			info("%s: shardindex already has online_mode=%v.", pl.shard, toOnline)
		} else {
			pl := pl
			apply(dry, fmt.Sprintf("set online_mode=%v in %s shardindex", toOnline, pl.shard), func() error {
				out := onlineRe.ReplaceAllString(pl.indexRaw, "online_mode="+strconv.FormatBool(toOnline))
				return os.WriteFile(pl.indexPath, []byte(out), 0o644)
			})
		}

		// 3) rename save folder
		if pl.user == pl.refUser {
			info("%s: save folder name already matches.", pl.shard)
			continue
		}
		from := filepath.Join(pl.parent, pl.user)
		to := filepath.Join(pl.parent, pl.refUser)
		if _, err := os.Stat(to); err == nil {
			die("Target folder already exists: %s", to)
		}
		apply(dry, fmt.Sprintf("rename %s: %s -> %s", pl.shard, pl.user, pl.refUser), func() error {
			return os.Rename(from, to)
		})
	}

	fmt.Println()
	if dry {
		dryMsg("Dry run finished. No files were changed.")
		return
	}
	ok("Done! '%s' is now an %s world. Start the game and load it.", srcName, target)
	info("Backup is at: %s (delete it when you are sure everything works).", backup)
}
