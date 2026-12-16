//go:build windows

package torrent

import (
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
		return exec.Command("explorer.exe", savePath).Start()
	}

	if st, err := os.Stat(savePath); err == nil && !st.IsDir() {
		return exec.Command("explorer.exe", "/select,", savePath).Start()
	}

	if len(info.Files) <= 1 {
		fileName := info.BestName()
		if len(info.Files) == 1 && len(info.Files[0].Path) > 0 {
			fileName = filepath.Join(info.Files[0].Path...)
		}

		filePath := filepath.Join(savePath, fileName)
		if _, err := os.Stat(filePath); err == nil {
			return exec.Command("explorer.exe", "/select,", filePath).Start()
		}
		return exec.Command("explorer.exe", savePath).Start()
	}

	targetDir := filepath.Join(savePath, info.BestName())
	return exec.Command("explorer.exe", targetDir).Start()
}
