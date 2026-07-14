package dbutil

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	_ "modernc.org/sqlite"

	"proxypal/modules/conf"
	"proxypal/modules/logger"
)

type Service struct {
	db         *sql.DB
	opCount    atomic.Int64
	stopBackup chan struct{}
}

func NewService() (*Service, error) {
	if err := os.MkdirAll(filepath.Dir(conf.DBPath), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir db dir: %w", err)
	}
	if err := os.MkdirAll(conf.BackupDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir backup dir: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", conf.DBPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(conf.DBMaxOpenConns)
	db.SetMaxIdleConns(conf.DBMaxIdleConns)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &Service{db: db, stopBackup: make(chan struct{})}

	if err := s.applySchema(); err != nil {
		return nil, err
	}

	go s.runBackupLoop()

	logger.Info("db ready", "path", conf.DBPath)
	return s, nil
}

func (s *Service) applySchema() error {
	b, err := os.ReadFile(conf.SchemaPath)
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	if _, err := s.db.Exec(string(b)); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
			return nil
		}
		return fmt.Errorf("apply schema: %w", err)
	}
	logger.Info("schema applied", "path", conf.SchemaPath)
	return nil
}

func (s *Service) Close() error {
	close(s.stopBackup)
	if err := s.backupNow(); err != nil {
		logger.Warn("final backup failed", "err", err)
	}
	return s.db.Close()
}