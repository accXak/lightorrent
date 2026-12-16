package internal

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	initialInputs []string
	initialOnce   sync.Once
)

func ConsumeInitialInputs() []string {
	initialOnce.Do(func() {
		if len(os.Args) > 1 {
			wd, _ := os.Getwd()
			initialInputs = ExtractInputs(os.Args[1:], wd)
		}
	})

	res := initialInputs
	initialInputs = nil
	return res
}

func OnSecondInstance(data application.SecondInstanceData) {
	app := application.Get()
	if app == nil {
		return
	}

	ShowWindow()

	if len(data.Args) > 1 {
		if inputs := ExtractInputs(data.Args[1:], data.WorkingDir); len(inputs) > 0 {
			app.Event.Emit("files:dropped", inputs)
		}
	}
}

func ExtractInputs(args []string, workDir string) []string {
	var res []string
	for _, arg := range args {
		clean := strings.TrimSpace(arg)
		lower := strings.ToLower(clean)

		if strings.HasPrefix(lower, "magnet:") {
			res = append(res, clean)
			continue
		}

		if strings.HasSuffix(lower, ".torrent") {
			if !filepath.IsAbs(clean) && workDir != "" {
				clean = filepath.Join(workDir, clean)
			}
			res = append(res, clean)
		}
	}
	return res
}
