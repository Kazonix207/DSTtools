package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func cleanupOld() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
	}
}

func newer(remote, local string) bool {
	r := strings.Split(strings.TrimPrefix(remote, "v"), ".")
	l := strings.Split(strings.TrimPrefix(local, "v"), ".")
	for i := 0; i < 3; i++ {
		var a, b int
		if i < len(r) {
			a, _ = strconv.Atoi(r[i])
		}
		if i < len(l) {
			b, _ = strconv.Atoi(l[i])
		}
		if a != b {
			return a > b
		}
	}
	return false
}

// fetchLatest asks GitHub for the latest release.
func fetchLatest(timeout time.Duration) (*release, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get("https://api.github.com/repos/" + repo + "/releases/latest")
	if err != nil {
		return nil, fmt.Errorf("no internet or GitHub unreachable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub answered HTTP %d", resp.StatusCode)
	}
	var rel release
	if json.NewDecoder(resp.Body).Decode(&rel) != nil {
		return nil, fmt.Errorf("bad response from GitHub")
	}
	return &rel, nil
}

// installRelease downloads the binary of rel for this OS/arch and replaces the
// running executable (the old one is kept as <exe>.old and removed on next run).
func installRelease(rel *release) (exe string, err error) {
	want := fmt.Sprintf("dstt_%s_%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		want += ".exe"
	}
	url := ""
	for _, a := range rel.Assets {
		if a.Name == want {
			url = a.URL
		}
	}
	if url == "" {
		return "", fmt.Errorf("no build found for %s/%s in the release", runtime.GOOS, runtime.GOARCH)
	}

	dl := &http.Client{Timeout: 60 * time.Second}
	r2, err := dl.Get(url)
	if err != nil {
		return "", fmt.Errorf("download failed")
	}
	defer r2.Body.Close()
	if r2.StatusCode != 200 {
		return "", fmt.Errorf("download failed (HTTP %d)", r2.StatusCode)
	}
	data, err := io.ReadAll(r2.Body)
	if err != nil || len(data) == 0 {
		return "", fmt.Errorf("download failed")
	}

	// Resolve the path BEFORE renaming: on Linux os.Executable() follows the
	// renamed file afterwards.
	exe, err = os.Executable()
	if err != nil {
		return "", fmt.Errorf("cannot locate executable")
	}
	// A running exe can be renamed on Windows, but not overwritten.
	if err := os.Rename(exe, exe+".old"); err != nil {
		return "", fmt.Errorf("cannot replace executable (%v)", err)
	}
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		os.Rename(exe+".old", exe) // roll back
		return "", fmt.Errorf("cannot write new version (%v)", err)
	}
	return exe, nil
}

// selfUpdate runs automatically before commands. It never blocks the user:
// on any problem it only prints a warning and returns.
func selfUpdate(args []string) {
	if os.Getenv("DSTT_NO_UPDATE") == "1" {
		return
	}
	info("Checking for updates on GitHub...")
	rel, err := fetchLatest(5 * time.Second)
	if err != nil {
		warn("Update check failed (%v). Continuing with v%s.", err, Version)
		return
	}
	if Version == "dev" || !newer(rel.Tag, Version) {
		ok("You are up to date (v%s).", Version)
		return
	}

	info("New version %s found, updating...", rel.Tag)
	exe, err := installRelease(rel)
	if err != nil {
		warn("%v. Continuing with v%s.", err, Version)
		return
	}
	ok("Updated to %s. Restarting...", rel.Tag)

	cmd := exec.Command(exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "DSTT_NO_UPDATE=1")
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		os.Exit(1)
	}
	os.Exit(0)
}

// manualUpdate implements `dstt --update`: check GitHub, update if a newer
// release exists, and report clearly what happened.
func manualUpdate() {
	banner()
	cleanupOld()
	info("Checking for updates on GitHub...")
	rel, err := fetchLatest(15 * time.Second)
	if err != nil {
		die("Update check failed: %v.", err)
	}
	if Version == "dev" {
		warn("This is a development build (no version number), so it cannot be compared with releases.")
		info("Latest release on GitHub: %s. To update a source install: git pull, then run install again.", rel.Tag)
		return
	}
	if !newer(rel.Tag, Version) {
		ok("You are up to date (v%s).", Version)
		return
	}
	info("New version %s found (you have v%s), updating...", rel.Tag, Version)
	if _, err := installRelease(rel); err != nil {
		die("Update failed: %v.", err)
	}
	ok("Updated to %s. Run 'dstt version' to confirm.", rel.Tag)
}
