package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// StorageService manages local-first project persistence and batch task records.
// Production migration replaces the JSON store with modernc.org/sqlite WAL mode.
type StorageService struct {
	mu      sync.RWMutex
	baseDir string
}

// NewStorageService creates a StorageService backed by ~/.vidglyph/data.
func NewStorageService() *StorageService {
	home, _ := os.UserHomeDir()
	baseDir := filepath.Join(home, ".vidglyph", "data")
	_ = os.MkdirAll(filepath.Join(baseDir, "projects"), 0o755)
	_ = os.MkdirAll(filepath.Join(baseDir, "batch"), 0o755)
	return &StorageService{baseDir: baseDir}
}

// SaveProject persists a project and its subtitle records atomically.
func (s *StorageService) SaveProject(project ProjectRecord, subtitles []SubtitleRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	detail := ProjectDetail{Project: project, Subtitles: subtitles}
	raw, err := json.MarshalIndent(detail, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.baseDir, "projects", project.ID+".json")
	return os.WriteFile(target, raw, 0o644)
}

// LoadProject loads a project and its subtitles by ID.
func (s *StorageService) LoadProject(projectID string) (*ProjectDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := filepath.Join(s.baseDir, "projects", projectID+".json")
	raw, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	var detail ProjectDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

// ListProjects returns all saved projects ordered by UpdatedAt desc.
func (s *StorageService) ListProjects() ([]ProjectRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries, err := os.ReadDir(filepath.Join(s.baseDir, "projects"))
	if err != nil {
		return []ProjectRecord{}, nil
	}
	var list []ProjectRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.baseDir, "projects", entry.Name()))
		if err != nil {
			continue
		}
		var detail ProjectDetail
		if err := json.Unmarshal(raw, &detail); err == nil {
			list = append(list, detail.Project)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].UpdatedAt > list[j].UpdatedAt
	})
	return list, nil
}

// DeleteProject removes a persisted project.
func (s *StorageService) DeleteProject(projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := filepath.Join(s.baseDir, "projects", projectID+".json")
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// SaveBatchTask persists a batch task record.
func (s *StorageService) SaveBatchTask(task BatchTaskRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.baseDir, "batch", task.ID+".json")
	return os.WriteFile(target, raw, 0o644)
}

// ListBatchTasks lists all saved batch tasks.
func (s *StorageService) ListBatchTasks() ([]BatchTaskRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries, err := os.ReadDir(filepath.Join(s.baseDir, "batch"))
	if err != nil {
		return []BatchTaskRecord{}, nil
	}
	var list []BatchTaskRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.baseDir, "batch", entry.Name()))
		if err != nil {
			continue
		}
		var task BatchTaskRecord
		if err := json.Unmarshal(raw, &task); err == nil {
			list = append(list, task)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})
	return list, nil
}

// ExportProjectBundle exports a project and its subtitles as a portable .vidglyph JSON bundle.
func (s *StorageService) ExportProjectBundle(projectID string, destPath string) error {
	detail, err := s.LoadProject(projectID)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(detail, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(destPath, raw, 0o644)
}

// ImportProjectBundle imports a .vidglyph bundle and persists it into the local store.
func (s *StorageService) ImportProjectBundle(bundlePath string) (*ProjectDetail, error) {
	raw, err := os.ReadFile(bundlePath)
	if err != nil {
		return nil, err
	}
	var detail ProjectDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return nil, err
	}
	if err := s.SaveProject(detail.Project, detail.Subtitles); err != nil {
		return nil, err
	}
	return &detail, nil
}
