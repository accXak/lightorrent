package torrent

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"lightorrent/internal"

	atorrent "github.com/anacrolix/torrent"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type TorrentDump struct {
	Hash      string `json:"hash"`
	Magnet    string `json:"magnet"`
	Path      string `json:"path"`
	Name      string `json:"name,omitempty"`
	Paused    bool   `json:"paused"`
	Completed bool   `json:"completed"`
	Files     []int  `json:"files,omitempty"`
	UpBytes   int64  `json:"up_bytes,omitempty"`
}

type TorrentOptions struct {
	Name      string
	Files     []int
	Paused    bool
	Completed bool
	UpBytes   int64
}

type TorrentItem struct {
	mu       sync.RWMutex
	client   *atorrent.Client
	storage  *internal.Storage
	notifier *notifications.NotificationService
	pc       storage.PieceCompletion

	t          *atorrent.Torrent
	info       *metainfo.Info
	hash       string
	magnet     string
	savePath   string
	customName string
	files      []int
	paused     bool
	completed  bool
	errStr     string

	selectedSize int64
	downBytes    int64
	upBytes      int64
	baseUpBytes  int64

	downSpeed *Speedometer
	upSpeed   *Speedometer
}

func NewTorrentItem(
	client *atorrent.Client,
	store *internal.Storage,
	pc storage.PieceCompletion,
	notifier *notifications.NotificationService,
	source string,
	path string,
	opts *TorrentOptions,
) (*TorrentItem, error) {
	if opts == nil {
		opts = &TorrentOptions{}
	}

	item := &TorrentItem{
		client:      client,
		storage:     store,
		notifier:    notifier,
		pc:          pc,
		savePath:    path,
		customName:  opts.Name,
		files:       opts.Files,
		paused:      opts.Paused,
		completed:   opts.Completed,
		upBytes:     opts.UpBytes,
		baseUpBytes: opts.UpBytes,
		downSpeed:   NewSpeedometer(),
		upSpeed:     NewSpeedometer(),
	}

	if strings.HasPrefix(source, "magnet:") {
		spec, err := atorrent.TorrentSpecFromMagnetUri(source)
		if err != nil {
			return nil, fmt.Errorf("invalid magnet uri: %w", err)
		}
		item.hash = spec.InfoHash.HexString()
		item.magnet = source
	} else {
		mi, err := metainfo.LoadFromFile(source)
		if err != nil {
			return nil, fmt.Errorf("failed to load torrent file: %w", err)
		}
		info, err := mi.UnmarshalInfo()
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal torrent info: %w", err)
		}
		item.hash = mi.HashInfoBytes().HexString()
		item.info = &info
		item.checkSize()
		item.magnet = mi.Magnet(nil, &info).String()

		_ = store.CopyTorrentFile(item.hash, source)
	}

	if err := item.startInClient(); err != nil {
		item.errStr = err.Error()
		return item, err
	}

	return item, nil
}

func (item *TorrentItem) startInClient() error {
	var spec *atorrent.TorrentSpec
	cachedTorrent := item.storage.TorrentFilePath(item.hash)

	if _, err := os.Stat(cachedTorrent); err == nil {
		mi, err := metainfo.LoadFromFile(cachedTorrent)
		if err != nil {
			return err
		}
		spec = atorrent.TorrentSpecFromMetaInfo(mi)
	} else if item.magnet != "" {
		var err error
		spec, err = atorrent.TorrentSpecFromMagnetUri(item.magnet)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("no torrent metadata or magnet available")
	}

	targetDir := item.savePath

	spec.Storage = storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir:   targetDir,
		PieceCompletion: item.pc,
	})

	t, _, err := item.client.AddTorrentSpec(spec)
	if err != nil {
		return err
	}

	item.t = t
	item.errStr = ""

	if t.Info() == nil {
		t.AllowDataDownload()
	} else if item.paused {
		t.DisallowDataDownload()
		t.DisallowDataUpload()
	} else {
		t.AllowDataDownload()
		t.AllowDataUpload()
	}

	if t.Info() != nil {
		item.info = t.Info()
		item.checkSize()
		item.stats()
	}

	go item.onMetadataReady(t)

	return nil
}

func (item *TorrentItem) onMetadataReady(t *atorrent.Torrent) {
	select {
	case <-t.GotInfo():
	case <-t.Closed():
		return
	}

	item.mu.Lock()
	if item.t != t {
		item.mu.Unlock()
		return
	}

	info := t.Info()
	item.info = info
	item.checkSize()
	mi := t.Metainfo()
	item.magnet = mi.Magnet(nil, info).String()
	_ = item.storage.SaveMetaInfo(item.hash, &mi)
	files := item.files

	stats := item.t.Stats()
	item.upBytes = item.baseUpBytes + stats.BytesWrittenData.Int64()
	item.mu.Unlock()

	if item.paused {
		t.DisallowDataDownload()
		t.DisallowDataUpload()
	}

	item.applyFilePriorities(t, files)
	item.stats()
}

func (item *TorrentItem) Toggle() bool {
	item.mu.Lock()
	defer item.mu.Unlock()

	if item.paused {
		item.paused = false
		if item.t == nil {
			if err := item.startInClient(); err != nil {
				item.errStr = err.Error()
				item.paused = true
				return false
			}
		} else {
			item.t.AllowDataDownload()
			item.t.AllowDataUpload()
		}
		return true
	}

	item.paused = true
	if item.t != nil {
		item.t.DisallowDataDownload()
		item.t.DisallowDataUpload()
	}
	item.downSpeed.Reset()
	item.upSpeed.Reset()

	return false
}

func (item *TorrentItem) UpdateFiles(files []int) {
	item.mu.Lock()
	item.files = files
	item.checkSize()
	t := item.t
	item.mu.Unlock()

	if t != nil {
		select {
		case <-t.GotInfo():
			item.applyFilePriorities(t, files)
			item.completed = false
		default:
			//
		}
	}
}

func (item *TorrentItem) applyFilePriorities(t *atorrent.Torrent, allowedFiles []int) {
	tFiles := t.Files()

	if len(allowedFiles) == 0 {
		for _, f := range tFiles {
			f.SetPriority(atorrent.PiecePriorityNormal)
		}
		return
	}

	allowedSet := make(map[int]struct{}, len(allowedFiles))
	for _, idx := range allowedFiles {
		allowedSet[idx] = struct{}{}
	}

	for _, f := range tFiles {
		f.SetPriority(atorrent.PiecePriorityNone)
	}

	for i, f := range tFiles {
		if _, ok := allowedSet[i]; ok {
			f.SetPriority(atorrent.PiecePriorityNormal)
		}
	}
}

func (item *TorrentItem) Drop(deleteFiles bool) {
	item.mu.Lock()
	defer item.mu.Unlock()

	if item.t != nil {
		item.t.Drop()
		item.t = nil
	}

	item.storage.RemoveTorrentFile(item.hash)

	if deleteFiles && item.info != nil {
		_ = item.storage.DeleteTorrentData(item.savePath, "", item.info)
	}
}

func (item *TorrentItem) Dump() TorrentDump {
	item.mu.RLock()
	defer item.mu.RUnlock()

	var filesCopy []int
	if item.files != nil {
		filesCopy = make([]int, len(item.files))
		copy(filesCopy, item.files)
	}

	upBytes := item.upBytes
	if item.t != nil {
		stats := item.t.Stats()
		upBytes = item.baseUpBytes + stats.BytesWrittenData.Int64()
	}

	return TorrentDump{
		Hash:      item.hash,
		Magnet:    item.magnet,
		Path:      item.savePath,
		Name:      item.customName,
		Paused:    item.paused,
		Completed: item.completed,
		Files:     filesCopy,
		UpBytes:   upBytes,
	}
}

func (item *TorrentItem) Show() TorrentShowDTO {
	item.mu.RLock()
	defer item.mu.RUnlock()

	item.stats()

	dto := TorrentShowDTO{
		Hash:       item.hash,
		Name:       item.hash,
		CustomName: item.customName,
		Error:      item.errStr,
		Paused:     item.paused,
		Size:       item.selectedSize,
		Down: TransferStatsDTO{
			Bytes: item.downBytes,
		},
		Up: TransferStatsDTO{
			Bytes: item.upBytes,
		},
	}

	if item.info != nil {
		dto.Name = item.info.BestName()
	}

	if item.paused || item.t == nil {
		return dto
	}

	stats := item.t.Stats()
	downloadedTraffic := stats.BytesReadData.Int64()
	uploadedTraffic := stats.BytesWrittenData.Int64()

	downBps := item.downSpeed.Update(downloadedTraffic)
	upBps := item.upSpeed.Update(uploadedTraffic)

	dto.Down = TransferStatsDTO{
		Bytes: item.downBytes,
		Speed: downBps,
	}

	remainingBytes := item.selectedSize - item.downBytes
	if remainingBytes > 0 && downBps > 0 {
		etaSec := remainingBytes / downBps
		dto.Down.Eta = &etaSec
	}

	dto.Up = TransferStatsDTO{
		Bytes: item.upBytes,
		Speed: upBps,
	}

	if item.selectedSize > 0 && item.downBytes >= item.selectedSize && !item.completed {
		item.completed = true

		app := application.Get()

		app.Event.Emit("system:notification", item.hash, "download.complete", item.customName+" ", "timeSensitive")
	}

	return dto
}

func (item *TorrentItem) checkSize() {
	if item.info == nil {
		item.selectedSize = 0
		return
	}

	if len(item.files) == 0 || len(item.info.Files) == 0 {
		item.selectedSize = item.info.TotalLength()
		return
	}

	var total int64
	for _, idx := range item.files {
		if idx >= 0 && idx < len(item.info.Files) {
			total += item.info.Files[idx].Length
		}
	}
	item.selectedSize = total
}

func (item *TorrentItem) stats() {
	if item.t == nil || item.t.Info() == nil {
		return
	}

	stats := item.t.Stats()
	item.upBytes = item.baseUpBytes + stats.BytesWrittenData.Int64()

	if len(item.files) == 0 {
		item.downBytes = item.t.BytesCompleted()
		return
	}

	var completed int64
	files := item.t.Files()
	for _, idx := range item.files {
		if idx >= 0 && idx < len(files) {
			completed += files[idx].BytesCompleted()
		}
	}
	item.downBytes = completed
}
