package main

import (
	"bytes"
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

//go:embed plugin/SpeedEditorLR.lrplugin
var pluginFS embed.FS

const pluginDirName = "SpeedEditorLR.lrplugin"

// Lightroom Classic laadt plugins automatisch uit deze map.
func pluginTarget() string {
	return filepath.Join(appDataDir(), "Adobe", "Lightroom", "Modules", pluginDirName)
}

// pluginStatus: "missing", "outdated" of "ok".
func pluginStatus() string {
	root := path.Join("plugin", pluginDirName)
	entries, _ := fs.ReadDir(pluginFS, root)
	if _, err := os.Stat(pluginTarget()); err != nil {
		return "missing"
	}
	for _, e := range entries {
		want, _ := pluginFS.ReadFile(path.Join(root, e.Name()))
		have, err := os.ReadFile(filepath.Join(pluginTarget(), e.Name()))
		if err != nil || !bytes.Equal(want, have) {
			return "outdated"
		}
	}
	return "ok"
}

func installPlugin() error {
	root := path.Join("plugin", pluginDirName)
	entries, err := fs.ReadDir(pluginFS, root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(pluginTarget(), 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		b, _ := pluginFS.ReadFile(path.Join(root, e.Name()))
		if err := os.WriteFile(filepath.Join(pluginTarget(), e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
