package media

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/sirupsen/logrus"
)

// PurgeLocalFiles removes media files from disk. Paths outside PathMedia are skipped.
func PurgeLocalFiles(paths []string) {
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		if !IsPathUnderMediaRoot(path) {
			logrus.Warnf("[MEDIA] skip purge outside media root: %s", path)
			continue
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			logrus.Warnf("[MEDIA] failed to remove %s: %v", path, err)
		}
	}
}

// IsPathUnderMediaRoot reports whether path resolves under the configured media directory.
func IsPathUnderMediaRoot(path string) bool {
	mediaRoot, err := filepath.Abs(config.PathMedia)
	if err != nil {
		return false
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(mediaRoot, absPath)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

// ResolveSafeMediaPath returns an absolute path when it is under PathMedia.
func ResolveSafeMediaPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", os.ErrNotExist
	}
	if !IsPathUnderMediaRoot(path) {
		return "", os.ErrPermission
	}
	return filepath.Abs(path)
}
