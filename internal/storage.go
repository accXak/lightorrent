package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anacrolix/torrent/metainfo"
)

const appDirName = "lightorrent"

type Storage struct {
	baseDir     string
	torrentsDir string
}

func NewStorage() (*Storage, error) {
	baseDir, err := resolveBaseDir(appDirName)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve app data dir: %w", err)
	}

	tDir := filepath.Join(baseDir, "torrents")
	if err := os.MkdirAll(tDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create torrents dir: %w", err)
	}

	return &Storage{
		baseDir:     baseDir,
		torrentsDir: tDir,
	}, nil
}

func resolveBaseDir(appName string) (string, error) {
	if exePath, err := os.Executable(); err == nil {
		if realExe, err := filepath.EvalSymlinks(exePath); err == nil {
			exePath = realExe
		}
		portableDir := getPortableDataDir()
		if portableDir != "" {
			if info, err := os.Stat(portableDir); err == nil && info.IsDir() && isDirWritable(portableDir) {
				return portableDir, nil
			}
		}
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(configDir, appName)
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}

	return appDir, nil
}

func getPortableDataDir() string {
	if appImagePath := os.Getenv("APPIMAGE"); appImagePath != "" {
		return filepath.Join(filepath.Dir(appImagePath), "Data")
	}

	if owd := os.Getenv("OWD"); owd != "" && strings.Contains(os.Getenv("APPDIR"), "/tmp/.mount_") {
		return filepath.Join(owd, "Data")
	}

	exePath, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exePath), "Data")
}

func isDirWritable(dir string) bool {
	tmp, err := os.CreateTemp(dir, ".write_test_*")
	if err != nil {
		return false
	}
	name := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(name)
	return true
}

func (s *Storage) BaseDir() string {
	return s.baseDir
}

func (s *Storage) jsonFilePath(name string) (string, error) {
	clean := filepath.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
		return "", fmt.Errorf("invalid storage file name: %q", name)
	}
	if !strings.HasSuffix(clean, ".json") {
		clean += ".json"
	}
	return filepath.Join(s.baseDir, clean), nil
}

func (s *Storage) DefaultDownloadDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Downloads")
}

func (s *Storage) Save(name string, v any) error {
	targetPath, err := s.jsonFilePath(name)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return writeFileAtomic(targetPath, data)
}

func Load[T any](s *Storage, name string) (T, error) {
	var zero T

	targetPath, err := s.jsonFilePath(name)
	if err != nil {
		return zero, err
	}

	data, err := os.ReadFile(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return zero, nil
		}
		return zero, err
	}

	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		return zero, err
	}
	return result, nil
}

func (s *Storage) TorrentFilePath(hash string) string {
	return filepath.Join(s.torrentsDir, hash+".torrent")
}

func (s *Storage) HasTorrentFile(hash string) bool {
	info, err := os.Stat(s.TorrentFilePath(hash))
	return err == nil && !info.IsDir()
}

func (s *Storage) SaveMetaInfo(hash string, mi *metainfo.MetaInfo) error {
	target := s.TorrentFilePath(hash)
	tmpFile, err := os.CreateTemp(s.torrentsDir, hash+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	if err := mi.Write(tmpFile); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	return os.Rename(tmpName, target)
}

func (s *Storage) CopyTorrentFile(hash, srcPath string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	return writeFileAtomic(s.TorrentFilePath(hash), data)
}

func (s *Storage) RemoveTorrentFile(hash string) {
	_ = os.Remove(s.TorrentFilePath(hash))
}

func (s *Storage) DeleteTorrentData(savePath, name string, info *metainfo.Info) error {
	if savePath == "" {
		return fmt.Errorf("empty savePath")
	}

	if info == nil {
		if name != "" {
			return removeSingleFile(filepath.Join(savePath, name))
		}
		return nil
	}

	targetName := info.BestName()
	if name != "" {
		targetName = name
	}

	targetPath := filepath.Join(savePath, targetName)

	if info.IsDir() {
		return os.RemoveAll(targetPath)
	}

	return removeSingleFile(targetPath)
}

func removeSingleFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(path + ".part"); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	tmpFile, err := os.CreateTemp(dir, ".tmp_*")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	return os.Rename(tmpName, targetPath)
}
