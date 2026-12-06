package app

import (
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/waygu-music-plugin/fnmusic"
)

// inheritMarker is left in the data folder once the sibling app's data has
// been copied, so that it is copied only once.
const inheritMarker = ".inherited-wagyu"

// siblingIdentifier is the sibling app's identifier, under which it keeps
// its logins in the system credential store.
const siblingIdentifier = "dev.egoist.cloudmusic"

// inheritOldApp copies the settings, where playback was left, the window
// and the Feiniu login of the sibling app, 肥牛音乐, once, so this app
// starts as that one stood. The sibling's data stays where it is. It must
// run after moveOldData and before anything reads the data.
func inheritOldApp() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, inheritMarker)); err == nil {
		return
	}
	old := filepath.Join(filepath.Dir(dir), "Wagyu "+filepath.Base(dir))
	if info, err := os.Stat(old); err != nil || !info.IsDir() {
		return
	}
	if oldSettings, err := os.ReadFile(filepath.Join(old, "settings.json")); err == nil {
		current, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
		_ = os.WriteFile(filepath.Join(dir, "settings.json"), mergeInheritedSettings(current, oldSettings), 0o600)
	}
	copyMissing(old, dir)
	if !mygo.IsDev() {
		inheritCredentials()
	}
	_ = os.WriteFile(filepath.Join(dir, inheritMarker), nil, 0o600)
}

// mergeInheritedSettings lays the sibling's settings over the current ones.
// The window material is this app's own choice, and the login shortcut is
// not carried over: the sibling's shortcut still starts the sibling, and
// the listener turns this app's on for themselves.
func mergeInheritedSettings(current, old []byte) []byte {
	var oldMap map[string]json.RawMessage
	if json.Unmarshal(old, &oldMap) != nil {
		return current
	}
	currentMap := map[string]json.RawMessage{}
	_ = json.Unmarshal(current, &currentMap)
	merged := map[string]json.RawMessage{}
	for k, v := range currentMap {
		merged[k] = v
	}
	for k, v := range oldMap {
		merged[k] = v
	}
	delete(merged, "material")
	if v, ok := currentMap["material"]; ok {
		merged["material"] = v
	}
	delete(merged, "launchAtLogin")
	out, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return current
	}
	return out
}

// copyMissing copies what is under src into dst, except what is already
// there, the settings that were merged, the sibling's update record, its
// logs and its half-written state files.
func copyMissing(src, dst string) {
	_ = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil || rel == "." {
			return nil
		}
		name := d.Name()
		if name == "settings.json" || name == "updater.json" || name == "logs" || strings.HasPrefix(name, ".state-") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			_ = os.MkdirAll(target, 0o700)
			return nil
		}
		if _, err := os.Stat(target); err == nil {
			return nil
		}
		in, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return nil
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			_ = os.Remove(target)
			return nil
		}
		_ = out.Close()
		return nil
	})
}

// inheritCredentials copies the built-in Feiniu login from the sibling's
// namespace in the system credential store to this app's, unless this app
// already has one.
func inheritCredentials() {
	key := string(fnmusic.ID) + "-credentials"
	if b, err := mygo.Secrets.Get(key); err == nil && len(b) > 0 {
		return
	}
	b, err := mygo.Secrets.Service(siblingIdentifier).Get(key)
	if err != nil || len(b) == 0 {
		return
	}
	_ = mygo.Secrets.Set(key, b)
}
