package hookagent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Record writes one hook input, scrubbed of secrets and user home paths, to
// DIR/<agent>-<UTC time>.json (file 0600) for use as a test fixture. DIR must
// be absolute; it is created 0700 when missing and refused when it is a
// symlink or open to group or others.
func Record(dir string, agent Agent, payload []byte, now time.Time) (string, error) {
	if _, err := Parse(string(agent)); err != nil {
		return "", err
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("record directory must be absolute")
	}
	if len(payload) > MaxInput {
		return "", errors.New("input exceeds the input bound")
	}
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", errors.New("cannot create the record directory")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("record directory is not a plain directory")
	}
	if info.Mode().Perm()&0077 != 0 {
		return "", errors.New("record directory must be private (0700)")
	}
	home, _ := os.UserHomeDir()
	payload = Scrub(payload, home)
	stamp := now.UTC().Format("20060102T150405.000000000Z")
	for attempt := 0; attempt < 100; attempt++ {
		name := fmt.Sprintf("%s-%s.json", agent, stamp)
		if attempt > 0 {
			name = fmt.Sprintf("%s-%s-%d.json", agent, stamp, attempt)
		}
		path := filepath.Join(dir, name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", errors.New("cannot create the record file")
		}
		_, writeErr := file.Write(payload)
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			return "", errors.New("cannot write the record file")
		}
		return path, nil
	}
	return "", errors.New("record file names exhausted")
}
