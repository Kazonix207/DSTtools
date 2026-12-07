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

func selfUpdate(args []string) {
	if os.Getenv("DSTT_NO_UPDATE") == "1" {
		return
	}
	info("Checking for updates on GitHub...")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://api.github.com/repos/" + repo + "/releases/latest")
	if err != nil || resp.StatusCode != 200 {
		warn("Update check failed (no internet or GitHub unreachable). Continuing with v%s.", Version)
		return
	}
	defer resp.Body.Close()
	var rel release
	if json.NewDecoder(resp.Body).Decode(&rel) != nil {
		warn("Update check failed (bad response). Continuing with v%s.", Version)
		return
	}
	if Version == "dev" || !newer(rel.Tag, Version) {
		ok("You are up to date (v%s).", Version)
		return
	}

	info("New version %s found, updating...", rel.Tag)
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
		warn("No build found for %s/%s in the release. Continuing with v%s.", runtime.GOOS, runtime.GOARCH, Version)
		return
	}

	dl := &http.Client{Timeout: 60 * time.Second}
	r2, err := dl.Get(url)
	if err != nil || r2.StatusCode != 200 {
		warn("Download failed. Continuing with v%s.", Version)
		return
	}
	defer r2.Body.Close()
	data, err := io.ReadAll(r2.Body)
	if err != nil || len(data) == 0 {
		warn("Download failed. Continuing with v%s.", Version)
		return
	}

	exe, err := os.Executable()
	if err != nil {
		warn("Cannot locate executable. Continuing with v%s.", Version)
		return
	}
	// A running exe can be renamed on Windows, but not overwritten.
	if err := os.Rename(exe, exe+".old"); err != nil {
		warn("Cannot replace executable (%v). Continuing with v%s.", err, Version)
		return
	}
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		os.Rename(exe+".old", exe) // roll back
		warn("Cannot write new version (%v). Continuing with v%s.", err, Version)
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
