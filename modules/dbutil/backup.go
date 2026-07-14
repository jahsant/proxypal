package dbutil

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"proxypal/modules/conf"
	"proxypal/modules/logger"
)

func (s *Service) runBackupLoop() {
	ticker := time.NewTicker(time.Duration(conf.BackupIntervalSec) * time.Second)
	defer ticker.Stop()
	check := time.NewTicker(5 * time.Second)
	defer check.Stop()
	for {
		select {
		case <-s.stopBackup:
			return
		case <-ticker.C:
			s.maybeBackup("interval")
		case <-check.C:
			if s.opCount.Load() >= conf.BackupOpsEvery {
				s.maybeBackup("ops")
			}
		}
	}
}

func (s *Service) maybeBackup(reason string) {
	if err := s.backupNow(); err != nil {
		logger.Warn("backup failed", "reason", reason, "err", err)
		return
	}
	s.opCount.Store(0)
	logger.Info("backup", "reason", reason)
}

func (s *Service) backupNow() error {
	if err := os.MkdirAll(conf.BackupDir, 0o755); err != nil {
		return err
	}
	name := time.Now().UTC().Format("2006-01-02_150405") + ".db"
	dest := filepath.Join(conf.BackupDir, name)
	escaped := strings.ReplaceAll(dest, "'", "''")
	if _, err := s.db.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return err
	}
	return s.prune()
}

func (s *Service) prune() error {
	entries, err := os.ReadDir(conf.BackupDir)
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() {
			files = append(files, e.Name())
		}
	}
	if len(files) <= conf.BackupKeep {
		return nil
	}
	sort.Strings(files)
	excess := len(files) - conf.BackupKeep
	for i := 0; i < excess; i++ {
		_ = os.Remove(filepath.Join(conf.BackupDir, files[i]))
	}
	return nil
}