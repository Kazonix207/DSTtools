package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// pickAccountFor returns the account folder that contains the given world.
func pickAccountFor(klei, world string) string {
	var hits []string
	for _, a := range kleiAccounts(klei) {
		if st, err := os.Stat(filepath.Join(klei, a, world)); err == nil && st.IsDir() {
			hits = append(hits, a)
		}
	}
	switch len(hits) {
	case 0:
		die("World folder '%s' not found in any account folder. Run 'dstt list All' to see the names.", world)
	case 1:
		return hits[0]
	}
	info("'%s' exists in several account folders:", world)
	for i, a := range hits {
		fmt.Printf("  %d) %s\n", i+1, a)
	}
	n, _ := strconv.Atoi(ask("Choose number:"))
	if n < 1 || n > len(hits) {
		die("Invalid choice.")
	}
	return hits[n-1]
}

// runChangeUserID renames a user-id folder inside a world:
//
//	dstt change UserId <Cluster_1> <OldUserId> <NewUserId>
//
// It renames <shard>/save/session/<newest session>/<OldUserId> for Master and
// Caves. A backup of the world is created first.
func runChangeUserID(world, oldID, newID string, dry bool) {
	for _, n := range []string{world, oldID, newID} {
		if !validName(n) {
			die("Invalid folder name: %q", n)
		}
	}
	if oldID == newID {
		die("Old and new user id are the same.")
	}
	if dry {
		dryMsg("Dry-run mode: no file will be changed.")
	}

	info("Checking Klei Documents...")
	klei := findKleiDir()
	if klei == "" {
		die("Klei Documents folder not found. Have you run Don't Starve Together at least once?")
	}
	acc := pickAccountFor(klei, world)
	cDir := filepath.Join(klei, acc, world)
	if _, err := os.Stat(filepath.Join(cDir, "cluster.ini")); err != nil {
		die("'%s' is not a world folder (no cluster.ini).", world)
	}
	ok("World: %s (account %s)", world, acc)
	warn("Close the game first. dstt makes an automatic backup before changing anything.")

	if !strings.HasPrefix(newID, "KU_") && !strings.HasPrefix(newID, "OU_") {
		warn("'%s' does not start with KU_ (online) or OU_ (offline). Make sure it is correct.", newID)
	}

	type job struct{ shard, from, to string }
	var jobs []job
	var available []string
	for _, shard := range []string{"Master", "Caves"} {
		root := filepath.Join(cDir, shard, "save", "session")
		sessions := listDirs(root)
		if len(sessions) == 0 {
			continue
		}
		parent := filepath.Join(root, sessions[0].Name())
		from := filepath.Join(parent, oldID)
		if st, err := os.Stat(from); err != nil || !st.IsDir() {
			for _, u := range listDirs(parent) {
				available = append(available, shard+": "+u.Name())
			}
			if shard == "Caves" {
				info("Caves: no '%s' folder, skipping.", oldID)
			}
			continue
		}
		to := filepath.Join(parent, newID)
		if _, err := os.Stat(to); err == nil {
			die("Target folder already exists: %s", to)
		}
		ok("%s: %s (%s) -> %s", shard, oldID, characterLabel(characterOf(from)), newID)
		jobs = append(jobs, job{shard, from, to})
	}
	if len(jobs) == 0 {
		fail("User id folder '%s' not found in %s.", oldID, world)
		if len(available) > 0 {
			info("Found instead:")
			for _, a := range available {
				fmt.Printf("  %s\n", a)
			}
		}
		info("Run 'dstt list UserId' to see all user ids.")
		os.Exit(1)
	}

	backup := filepath.Join(klei, acc, world+"_backup_"+time.Now().Format("20060102_150405"))
	apply(dry, "create backup "+backup, func() error { return copyDir(cDir, backup) })
	for _, j := range jobs {
		j := j
		apply(dry, fmt.Sprintf("rename %s: %s -> %s", j.shard, oldID, newID), func() error {
			return os.Rename(j.from, j.to)
		})
	}

	fmt.Println()
	if dry {
		dryMsg("Dry run finished. No files were changed.")
		return
	}
	ok("Done! '%s' now uses user id %s.", world, newID)
	info("Backup is at: %s (delete it when you are sure everything works).", backup)
}
