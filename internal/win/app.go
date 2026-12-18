package win

import "sync"

var (
	loadOnce sync.Once
	loaded   *Info
	loadErr  error
)

func Current() (*Info, error) {
	loadOnce.Do(func() {
		loaded, loadErr = Load()
	})
	return loaded, loadErr
}

func ProductName() string {
	if info, err := Current(); err == nil && info != nil && info.ProductName != "" {
		return info.ProductName
	}
	return "Music assist"
}

func CurrentVersion() string {
	info, err := Current()
	if err != nil || info == nil {
		return "0.0.0"
	}
	if info.ProductVersion != "" {
		return info.ProductVersion
	}
	if !info.FileVersion.IsZero() {
		return info.FileVersion.String()
	}
	return "0.0.0"
}
