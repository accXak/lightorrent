//go:build !windows

package torrent

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
)

func (item *TorrentItem) Reveal() error {
	item.mu.RLock()
	savePath := filepath.Clean(item.savePath)
	info := item.info
	item.mu.RUnlock()

	if info == nil {
		return openDir(savePath)
	}

	if st, err := os.Stat(savePath); err == nil && !st.IsDir() {
		return revealFile(savePath)
	}

	if len(info.Files) <= 1 {
		fileName := info.BestName()
		if len(info.Files) == 1 && len(info.Files[0].Path) > 0 {
			fileName = filepath.Join(info.Files[0].Path...)
		}

		filePath := filepath.Join(savePath, fileName)
		if _, err := os.Stat(filePath); err == nil {
			return revealFile(filePath)
		}
		return openDir(savePath)
	}

	targetDir := filepath.Join(savePath, info.BestName())
	return openDir(targetDir)
}

func revealFile(targetPath string) error {
	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		absPath = targetPath
	}

	fileURI := (&url.URL{Scheme: "file", Path: absPath}).String()

	cmd := exec.Command(
		"dbus-send",
		"--session",
		"--dest=org.freedesktop.FileManager1",
		"--type=method_call",
		"/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1.ShowItems",
		"array:string:"+fileURI,
		"string:",
	)
	if err := cmd.Start(); err == nil {
		return nil
	}

	return openDir(filepath.Dir(absPath))
}

func openDir(dirPath string) error {
	return exec.Command("xdg-open", dirPath).Start()
}
