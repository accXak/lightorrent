package torrent

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"lightorrent/internal"

	atorrent "github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"golang.org/x/time/rate"
)

type TorrentFileDTO struct {
	Index     int    `json:"index"`
	Path      string `json:"path"`
	Length    int64  `json:"length"`
	Completed int64  `json:"completed"`
	Selected  bool   `json:"selected"`
}

type TorrentPreviewDTO struct {
	Hash      string           `json:"hash"`
	Name      string           `json:"name"`
	TotalSize int64            `json:"total_size"`
	Files     []TorrentFileDTO `json:"files"`
}

type TorrentDetailsDTO struct {
	TorrentShowDTO
	SavePath   string           `json:"save_path"`
	TotalSize  int64            `json:"total_size"`
	PeersCount int              `json:"peers_count"`
	Files      []TorrentFileDTO `json:"files"`
}

type TorrentService struct {
	app *application.App

	client   *atorrent.Client
	storage  *internal.Storage
	notifier *notifications.NotificationService
	power    *internal.PowerService
	pc       storage.PieceCompletion

	downloadLimiter *rate.Limiter
	uploadLimiter   *rate.Limiter

	mu        sync.RWMutex
	saveMu    sync.Mutex
	tickerWG  sync.WaitGroup
	lastDumps []TorrentDump
	items     map[string]*TorrentItem
	order     []string
	stopTick  chan struct{}
	previews  map[string]context.CancelFunc
	adding    map[string]bool
}

type nopPiece struct{}

func (nopPiece) ReadAt([]byte, int64) (int, error)  { return 0, io.EOF }
func (nopPiece) WriteAt([]byte, int64) (int, error) { return 0, nil }
func (nopPiece) MarkComplete() error                { return nil }
func (nopPiece) MarkNotComplete() error             { return nil }
func (nopPiece) Completion() storage.Completion     { return storage.Completion{Complete: false, Ok: true} }

type nopStorage struct{}

func (nopStorage) OpenTorrent(_ context.Context, _ *metainfo.Info, _ metainfo.Hash) (storage.TorrentImpl, error) {
	return storage.TorrentImpl{
		Piece: func(p metainfo.Piece) storage.PieceImpl { return nopPiece{} },
		Close: func() error { return nil },
	}, nil
}

func NewTorrentService(storage *internal.Storage, notifier *notifications.NotificationService) *TorrentService {
	return &TorrentService{
		notifier: notifier,
		storage:  storage,
		items:    make(map[string]*TorrentItem),
		stopTick: make(chan struct{}),
		previews: make(map[string]context.CancelFunc),
		adding:   make(map[string]bool),
	}
}
func (s *TorrentService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.app = application.Get()

	baseDir := s.storage.BaseDir()

	pc, err := storage.NewDefaultPieceCompletionForDir(baseDir)
	if err != nil {
		return fmt.Errorf("failed to init piece completion: %w", err)
	}
	s.pc = pc

	cfg := atorrent.NewDefaultClientConfig()

	dlLimiter := rate.NewLimiter(rate.Inf, 64*1024)
	ulLimiter := rate.NewLimiter(rate.Inf, 64*1024)
	cfg.DownloadRateLimiter = dlLimiter
	cfg.UploadRateLimiter = ulLimiter
	s.downloadLimiter = dlLimiter
	s.uploadLimiter = ulLimiter

	cfg.DataDir = baseDir
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir:   baseDir,
		PieceCompletion: pc,
	})
	cfg.DisableAggressiveUpload = false

	cfg.Seed = true

	client, err := atorrent.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("failed to create torrent client: %w", err)
	}
	s.client = client

	s.power = internal.NewPowerService(
		s.notifier,
		func(action internal.PowerAction) {
			if s.app != nil {
				var payload any = nil
				if action != internal.PowerActionNone {
					payload = string(action)
				}
				s.app.Event.Emit("power:status", payload)
			}
		},
		func(seconds int) {
			if s.app != nil {
				s.app.Event.Emit("power:timer", seconds)
			}
		},
	)

	s.notifier.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			return
		}

		id := result.Response.ID

		switch {
		case strings.HasPrefix(id, "power:"):
			s.power.Cancel()
		}

		internal.ShowWindow()
	})

	s.restoreSession()
	s.tickerWG.Add(1)
	go s.startTicker()
	return nil
}

func (s *TorrentService) ServiceShutdown() error {
	close(s.stopTick)
	s.tickerWG.Wait()
	s.saveSession()

	if s.client != nil {
		s.client.Close()
	}
	if s.pc != nil {
		_ = s.pc.Close()
	}
	return nil
}

func (s *TorrentService) startTicker() {
	defer s.tickerWG.Done()

	ticker := time.NewTicker(1 * time.Second)
	saveTicker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	defer saveTicker.Stop()

	for {
		select {
		case <-s.stopTick:
			return
		case <-ticker.C:
			s.powerCheck(false)
			list := s.TorrentsList()
			if s.app != nil && len(list) > 0 {
				s.app.Event.Emit("torrents:updated", list)
			}
		case <-saveTicker.C:
			s.saveSession()
		}
	}
}

func (s *TorrentService) NotificationMake(id, title, body, level string) error {
	if s.notifier == nil {
		return fmt.Errorf("notification service is not initialized")
	}

	opts := notifications.NotificationOptions{
		ID:                id,
		Title:             title,
		Body:              body,
		InterruptionLevel: level,
	}

	return s.notifier.SendNotification(opts)
}

func (s *TorrentService) ConsumeInitialFiles() []string {
	return internal.ConsumeInitialInputs()
}

func (s *TorrentService) SpeedLimits(up, down int64) {
	applyLimit(s.uploadLimiter, up)
	applyLimit(s.downloadLimiter, down)
}

func applyLimit(limiter *rate.Limiter, bytesPerSec int64) {
	if bytesPerSec <= 0 {
		limiter.SetLimit(rate.Inf)
		return
	}

	burst := max(int(bytesPerSec), 64*1024)
	limiter.SetBurst(burst)
	limiter.SetLimit(rate.Limit(bytesPerSec))
}

func (s *TorrentService) PowerToggle(mode string) (*string, error) {
	if mode != "" && !s.hasActiveDownloads() {
		s.power.Cancel()
		return nil, fmt.Errorf("inactive")
	}

	res := s.power.Toggle(internal.PowerAction(mode))
	if res == internal.PowerActionNone {
		return nil, nil
	}

	val := string(res)
	return &val, nil
}

func (s *TorrentService) PowerStatus() *string {
	res := s.power.GetAction()
	if res == internal.PowerActionNone {
		return nil
	}
	val := string(res)
	return &val
}

func (s *TorrentService) powerCheck(user bool) {
	if s.power == nil || s.power.GetAction() == internal.PowerActionNone {
		return
	}

	if s.hasActiveDownloads() {
		return
	}

	if user {
		s.power.Cancel()
	} else {
		s.power.Trigger()
	}
}

func (s *TorrentService) hasActiveDownloads() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.items {
		if !item.paused && item.downBytes < item.selectedSize {
			return true
		}
	}
	return false
}

func (s *TorrentService) TorrentsList() []TorrentShowDTO {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]TorrentShowDTO, 0, len(s.order))
	for _, hash := range s.order {
		if item, ok := s.items[hash]; ok {
			result = append([]TorrentShowDTO{item.Show()}, result...)
		}
	}
	return result
}

func (s *TorrentService) TorrentPreview(source string) (TorrentPreviewDTO, error) {
	if !strings.HasPrefix(source, "magnet:") {
		mi, err := metainfo.LoadFromFile(source)
		if err != nil {
			return TorrentPreviewDTO{}, fmt.Errorf("failed to load torrent file: %w", err)
		}
		info, err := mi.UnmarshalInfo()
		if err != nil {
			return TorrentPreviewDTO{}, fmt.Errorf("failed to parse torrent info: %w", err)
		}
		return buildPreviewFromInfo(mi.HashInfoBytes().HexString(), &info), nil
	}

	spec, err := atorrent.TorrentSpecFromMagnetUri(source)
	if err != nil {
		return TorrentPreviewDTO{}, fmt.Errorf("invalid magnet uri: %w", err)
	}

	hash := spec.InfoHash.HexString()

	s.mu.RLock()
	existing, exists := s.items[hash]
	s.mu.RUnlock()

	if exists {
		existing.mu.RLock()
		info := existing.info
		existing.mu.RUnlock()
		if info != nil {
			return buildPreviewFromInfo(hash, info), nil
		}
	}

	s.mu.Lock()
	if prevCancel, ok := s.previews[hash]; ok {
		prevCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	s.previews[hash] = cancel
	s.mu.Unlock()

	spec.Storage = nopStorage{}

	t, _, err := s.client.AddTorrentSpec(spec)
	if err != nil {
		cancel()
		s.mu.Lock()
		delete(s.previews, hash)
		s.mu.Unlock()
		return TorrentPreviewDTO{}, err
	}

	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.previews, hash)
		_, inSession := s.items[hash]
		isAdding := s.adding[hash]
		s.mu.Unlock()

		if !inSession && !isAdding && t != nil {
			t.Drop()
		}
	}()

	t.AllowDataDownload()

	select {
	case <-t.GotInfo():
		return buildPreviewFromInfo(hash, t.Info()), nil
	case <-ctx.Done():
		return TorrentPreviewDTO{}, fmt.Errorf("preview cancelled or timed out")
	}
}

func (s *TorrentService) TorrentAdd(source, path, name string, paused bool, onlyFiles []int) (string, error) {
	var infoHash metainfo.Hash
	if strings.HasPrefix(source, "magnet:") {
		spec, err := atorrent.TorrentSpecFromMagnetUri(source)
		if err != nil {
			return "", fmt.Errorf("torrent.magnet.invalid")
		}
		infoHash = spec.InfoHash
	} else {
		mi, err := metainfo.LoadFromFile(source)
		if err != nil {
			return "", fmt.Errorf("failed to load torrent file: %w", err)
		}
		infoHash = mi.HashInfoBytes()
	}

	hash := infoHash.HexString()

	s.mu.Lock()
	if _, exists := s.items[hash]; exists {
		s.mu.Unlock()
		return hash, fmt.Errorf("torrent.exists")
	}
	if s.adding[hash] {
		s.mu.Unlock()
		return hash, fmt.Errorf("torrent is already being added")
	}

	s.adding[hash] = true

	if cancelPreview, hasPreview := s.previews[hash]; hasPreview {
		cancelPreview()
		delete(s.previews, hash)
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.adding, hash)
		s.mu.Unlock()
	}()

	if tempTorrent, ok := s.client.Torrent(infoHash); ok {
		tempTorrent.Drop()
	}

	opts := &TorrentOptions{
		Name:   name,
		Files:  onlyFiles,
		Paused: paused,
	}

	item, err := NewTorrentItem(s.client, s.storage, s.pc, s.notifier, source, path, opts)
	if err != nil && item == nil {
		return "", err
	}

	s.mu.Lock()
	s.items[item.hash] = item
	s.order = append(s.order, item.hash)
	s.mu.Unlock()

	s.saveSession()
	s.emitImmediateUpdate()

	return item.hash, nil
}

func (s *TorrentService) TorrentInfo(hash string) (TorrentDetailsDTO, error) {
	item, err := s.getItem(hash)
	if err != nil {
		return TorrentDetailsDTO{}, err
	}

	show := item.Show()

	item.mu.RLock()
	defer item.mu.RUnlock()

	details := TorrentDetailsDTO{
		TorrentShowDTO: show,
		SavePath:       item.savePath,
	}

	if item.t != nil {
		details.PeersCount = item.t.Stats().ActivePeers
		select {
		case <-item.t.GotInfo():
			tFiles := item.t.Files()
			details.Files = make([]TorrentFileDTO, 0, len(tFiles))
			for i, f := range tFiles {
				details.TotalSize += f.Length()
				details.Files = append(details.Files, TorrentFileDTO{
					Index:     i,
					Path:      f.DisplayPath(),
					Length:    f.Length(),
					Completed: f.BytesCompleted(),
					Selected:  f.Priority() != atorrent.PiecePriorityNone,
				})
			}
			return details, nil
		default:
		}
	}

	if item.info != nil {
		allowedSet := make(map[int]struct{}, len(item.files))
		for _, idx := range item.files {
			allowedSet[idx] = struct{}{}
		}
		allSelected := len(item.files) == 0

		upverted := item.info.UpvertedFiles()
		details.Files = make([]TorrentFileDTO, 0, len(upverted))
		for i, f := range upverted {
			details.TotalSize += f.Length
			_, selected := allowedSet[i]
			if allSelected {
				selected = true
			}
			details.Files = append(details.Files, TorrentFileDTO{
				Index:    i,
				Path:     filepath.Join(f.Path...),
				Length:   f.Length,
				Selected: selected,
			})
		}
	}

	return details, nil
}

func (s *TorrentService) TorrentToggle(hash string) (bool, error) {
	s.mu.RLock()
	item, ok := s.items[hash]
	s.mu.RUnlock()

	if !ok {
		return false, fmt.Errorf("torrent %s not found", hash)
	}

	paused := item.Toggle()
	s.emitImmediateUpdate()
	go s.saveSession()

	s.powerCheck(true)

	return paused, nil
}

func (s *TorrentService) TorrentUpdate(hash string, files []int) error {
	item, err := s.getItem(hash)
	if err != nil {
		return err
	}

	item.UpdateFiles(files)
	s.saveSession()
	s.emitImmediateUpdate()
	return nil
}

func (s *TorrentService) TorrentDrop(hash string, deleteFiles bool) error {
	s.mu.Lock()
	item, exists := s.items[hash]
	if !exists {
		s.mu.Unlock()
		return fmt.Errorf("torrent not found: %s", hash)
	}

	delete(s.items, hash)
	for i, h := range s.order {
		if h == hash {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	s.mu.Unlock()

	item.Drop(deleteFiles)
	s.saveSession()
	s.emitImmediateUpdate()
	return nil
}

func (s *TorrentService) TorrentReveal(hash string) error {
	s.mu.RLock()
	item, ok := s.items[hash]
	s.mu.RUnlock()

	if !ok {
		return fmt.Errorf("torrent %s not found", hash)
	}

	return item.Reveal()
}

func (s *TorrentService) getItem(hash string) (*TorrentItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.items[hash]
	if !ok {
		return nil, fmt.Errorf("torrent not found: %s", hash)
	}
	return item, nil
}
func (s *TorrentService) emitImmediateUpdate() {
	if s.app != nil {
		s.app.Event.Emit("torrents:updated", s.TorrentsList())
	}
}
func (s *TorrentService) saveSession() {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	s.mu.RLock()
	dumps := make([]TorrentDump, 0, len(s.order))
	for _, hash := range s.order {
		if item, ok := s.items[hash]; ok {
			dumps = append(dumps, item.Dump())
		}
	}
	s.mu.RUnlock()

	if reflect.DeepEqual(dumps, s.lastDumps) {
		return
	}

	if err := s.storage.Save("session", dumps); err == nil {
		s.lastDumps = dumps
	}
}

func (s *TorrentService) restoreSession() {
	dumps, err := internal.Load[[]TorrentDump](s.storage, "session")
	if err != nil || len(dumps) == 0 {
		return
	}

	for _, d := range dumps {
		source := d.Magnet
		if s.storage.HasTorrentFile(d.Hash) {
			source = s.storage.TorrentFilePath(d.Hash)
		}

		opts := &TorrentOptions{
			Name:      d.Name,
			Files:     d.Files,
			Paused:    d.Paused,
			Completed: d.Completed,
			UpBytes:   d.UpBytes,
		}
		item, err := NewTorrentItem(s.client, s.storage, s.pc, s.notifier, source, d.Path, opts)
		if err != nil && item == nil {
			continue
		}

		s.mu.Lock()
		s.items[item.hash] = item
		s.order = append(s.order, item.hash)
		s.mu.Unlock()
	}
}
func buildPreviewFromInfo(hash string, info *metainfo.Info) TorrentPreviewDTO {
	if info == nil {
		return TorrentPreviewDTO{
			Hash:  hash,
			Files: make([]TorrentFileDTO, 0),
		}
	}

	torrentName := info.BestName()
	var files []TorrentFileDTO

	if len(info.Files) > 0 {
		files = make([]TorrentFileDTO, 0, len(info.Files))
		for i, f := range info.Files {
			files = append(files, TorrentFileDTO{
				Index:  i,
				Path:   strings.Join(f.BestPath(), "/"),
				Length: f.Length,
			})
		}
	} else {
		files = []TorrentFileDTO{
			{
				Index:  0,
				Path:   torrentName,
				Length: info.Length,
			},
		}
	}

	return TorrentPreviewDTO{
		Hash:  hash,
		Name:  torrentName,
		Files: files,
	}
}
