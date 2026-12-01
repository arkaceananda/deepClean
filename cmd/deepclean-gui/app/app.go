package app

import (
	"time"

	"deepClean/internal/config"
	"deepClean/internal/core"
)

type App struct {
	Last []core.FileInfo
}

func NewApp() *App { return &App{} }

func (a *App) Scan(path string, days int, minSizeMB float64, risk string) ([]core.FileInfo, error) {
	if path == "" {
		path = "/"
	}
	if days <= 0 {
		days = 90
	}
	if minSizeMB <= 0 {
		minSizeMB = 1
	}
	if risk == "" {
		risk = "all"
	}
	res, err := core.Scan(path, int64(minSizeMB*1e6), time.Duration(days)*24*time.Hour, 500)
	if err != nil {
		return nil, err
	}
	if risk != "all" {
		filtered := res.Files[:0]
		var total int64
		for _, f := range res.Files {
			if f.Risk == risk {
				filtered = append(filtered, f)
				total += f.Size
			}
		}
		res.Files = filtered
		res.TotalSize = total
	}
	a.Last = res.Files
	cfg, _ := config.Load()
	cfg.Path = path
	cfg.Days = days
	cfg.MinSizeMB = minSizeMB
	cfg.Risk = risk
	_ = config.Save(cfg)
	return res.Files, nil
}

func (a *App) LoadConfig() (config.Config, error) {
	return config.Load()
}

func (a *App) OpenPath(p string) {
	// no-op here; UI handles via exec
	_ = p
}
