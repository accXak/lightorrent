package settings

import (
	"lightorrent/internal"
	"sync"
)

type SpeedLimits struct {
	Up   int64 `json:"up"`
	Down int64 `json:"down"`
}

type AppSettings struct {
	DefaultDir string      `json:"defaultDir"`
	LastDir    string      `json:"lastDir"`
	Dirs       []string    `json:"dirs"`
	Limits     SpeedLimits `json:"limits"`
	Frame      bool        `json:"frame"`
	Theme      string      `json:"theme"`
	Color      string      `json:"color"`
	Locale     string      `json:"locale"`
}

type SettingsService struct {
	mu      sync.RWMutex
	storage *internal.Storage
	current AppSettings
}

func NewSettingsService(storage *internal.Storage) *SettingsService {
	s := &SettingsService{
		storage: storage,
		current: defaultSettings(),
	}

	s.current.DefaultDir = s.storage.DefaultDownloadDir()

	if loaded, err := internal.Load[AppSettings](storage, "settings"); err == nil && loaded.Theme != "" {
		s.current = loaded
	}
	return s
}

func defaultSettings() AppSettings {
	return AppSettings{
		Theme:  "dark",
		Frame:  true,
		Color:  "",
		Locale: "",
		Limits: SpeedLimits{Up: 0, Down: 0},
		Dirs:   []string{},
	}
}

func (s *SettingsService) Get() AppSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *SettingsService) Update(next AppSettings) error {
	s.mu.Lock()
	s.current = next
	s.mu.Unlock()

	return s.storage.Save("settings", next)
}
