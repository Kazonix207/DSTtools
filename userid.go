package main

import (
	"bytes"
	"compress/zlib"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// characterNames maps a character prefab (what the save file stores) to the
// name shown in game. Unknown prefabs (mod characters) are shown as-is.
var characterNames = map[string]string{
	"wilson":       "Wilson",
	"willow":       "Willow",
	"wolfgang":     "Wolfgang",
	"wendy":        "Wendy",
	"wx78":         "WX-78",
	"wickerbottom": "Wickerbottom",
	"woodie":       "Woodie",
	"wes":          "Wes",
	"waxwell":      "Maxwell",
	"wathgrithr":   "Wigfrid",
	"webber":       "Webber",
	"winona":       "Winona",
	"warly":        "Warly",
	"wortox":       "Wortox",
	"wormwood":     "Wormwood",
	"wurt":         "Wurt",
	"walter":       "Walter",
	"wanda":        "Wanda",
	"wonkey":       "Wonkey",
}

const noCharacter = "(character not found yet)"

// characterLabel turns a prefab into a human readable name.
func characterLabel(prefab string) string {
	if prefab == "" {
		return noCharacter
	}
	if n, found := characterNames[strings.ToLower(prefab)]; found {
		return n
	}
	return prefab
}

// decodeSave returns the Lua text of a save file. Current DST saves are plain
// text; a "KLEI" header followed by zlib data is handled as well.
func decodeSave(b []byte) string {
	if bytes.HasPrefix(b, []byte("KLEI")) {
		for _, off := range []int{11, 10, 12} {
			if off >= len(b) {
				continue
			}
			zr, err := zlib.NewReader(bytes.NewReader(b[off:]))
			if err != nil {
				continue
			}
			out, _ := io.ReadAll(io.LimitReader(zr, 64<<20))
			if len(out) > 0 {
				return string(out)
			}
		}
	}
	return string(b)
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentChar(c byte) bool { return isIdentStart(c) || (c >= '0' && c <= '9') }

// readQuoted reads a quoted Lua string starting at src[i] and returns its raw
// content and the index just after the closing quote.
func readQuoted(src string, i int) (string, int) {
	q := src[i]
	j := i + 1
	for j < len(src) && src[j] != q {
		if src[j] == '\\' {
			j++
		}
		j++
	}
	if j > len(src) {
		j = len(src)
	}
	end := j
	if j < len(src) {
		end = j + 1
	}
	return src[i+1 : j], end
}

func skipSpaces(src string, i int) int {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	return i
}

// topLevelPrefab finds the prefab of the outermost table in a Lua save such as
//
//	return {age=1,data={...},prefab="wilson"}
//
// Only the first nesting level is checked, so prefabs of items inside the
// player's inventory are ignored.
func topLevelPrefab(src string) string {
	depth := 0
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '{':
			depth++
			i++
		case c == '}':
			depth--
			i++
		case c == '"' || c == '\'':
			s, end := readQuoted(src, i)
			// ["prefab"] = "name"
			if depth == 1 && s == "prefab" && i > 0 && src[i-1] == '[' {
				k := skipSpaces(src, end)
				if k < len(src) && src[k] == ']' {
					if v, ok := prefabValue(src, k+1); ok {
						return v
					}
				}
			}
			i = end
		case isIdentStart(c):
			j := i
			for j < len(src) && isIdentChar(src[j]) {
				j++
			}
			// prefab = "name"
			if depth == 1 && src[i:j] == "prefab" {
				if v, ok := prefabValue(src, j); ok {
					return v
				}
			}
			i = j
		default:
			i++
		}
	}
	return ""
}

// prefabValue parses `= "value"` starting at src[i].
func prefabValue(src string, i int) (string, bool) {
	i = skipSpaces(src, i)
	if i >= len(src) || src[i] != '=' || (i+1 < len(src) && src[i+1] == '=') {
		return "", false
	}
	i = skipSpaces(src, i+1)
	if i >= len(src) || (src[i] != '"' && src[i] != '\'') {
		return "", false
	}
	v, _ := readQuoted(src, i)
	return v, v != ""
}

// characterOf reads the character prefab saved in a player's user-id folder
// (<shard>/save/session/<id>/<KU_xxxx>). It returns "" when nothing is found.
func characterOf(userDir string) string {
	es, err := os.ReadDir(userDir)
	if err != nil {
		return ""
	}
	var files []string
	for _, e := range es {
		if e.IsDir() || strings.HasSuffix(strings.ToLower(e.Name()), ".meta") {
			continue
		}
		files = append(files, e.Name())
	}
	// Save files are numbered 0000000001, 0000000002 ...; the newest is last.
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	for i, f := range files {
		if i >= 5 {
			break
		}
		p := filepath.Join(userDir, f)
		if st, err := os.Stat(p); err != nil || st.Size() > 16<<20 {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if prefab := topLevelPrefab(decodeSave(b)); prefab != "" {
			return prefab
		}
	}
	return ""
}
