package torrent

type TransferStatsDTO struct {
	Bytes int64  `json:"bytes"`
	Speed int64  `json:"speed"`
	Eta   *int64 `json:"eta,omitempty"`
}

type TorrentShowDTO struct {
	Hash       string           `json:"hash"`
	Name       string           `json:"name"`
	CustomName string           `json:"custom_name,omitempty"`
	Down       TransferStatsDTO `json:"down"`
	Up         TransferStatsDTO `json:"up"`
	Error      string           `json:"error,omitempty"`
	Paused     bool             `json:"paused"`
	Size       int64            `json:"size"`
}

type TorrentDumpDTO struct {
	Hash    string `json:"hash"`
	Magnet  string `json:"magnet"`
	Path    string `json:"path"`
	Name    string `json:"name"`
	Started bool   `json:"started"`
	Files   []int  `json:"files"`
}
