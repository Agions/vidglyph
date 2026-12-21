package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
)

var validRecordIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func validateRecordID(id string) error {
	if !validRecordIDPattern.MatchString(id) {
		return fmt.Errorf("invalid record id: %q", id)
	}
	return nil
}

func atomicWriteFile(target string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// StorageService manages local-first project persistence and batch task records.
// Maintains a lightweight projects/index.json metadata index to avoid full subtitle deserialization on ListProjects.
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
	if err := validateRecordID(project.ID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	detail := ProjectDetail{Project: project, Subtitles: subtitles}
	raw, err := json.MarshalIndent(detail, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.baseDir, "projects", project.ID+".json")
	if err := atomicWriteFile(target, raw, 0o644); err != nil {
		return err
	}
	s.upsertProjectIndexLocked(project)
	return nil
}

// LoadProject loads a project and its subtitles by ID.
func (s *StorageService) LoadProject(projectID string) (*ProjectDetail, error) {
	if err := validateRecordID(projectID); err != nil {
		return nil, err
	}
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
// Reads from projects/index.json when present, rebuilding it from disk if missing.
func (s *StorageService) ListProjects() ([]ProjectRecord, error) {
	s.mu.RLock()
	indexPath := filepath.Join(s.baseDir, "projects", "index.json")
	if raw, err := os.ReadFile(indexPath); err == nil {
		var indexed []ProjectRecord
		if err := json.Unmarshal(raw, &indexed); err == nil {
			s.mu.RUnlock()
			sort.Slice(indexed, func(i, j int) bool {
				return indexed[i].UpdatedAt > indexed[j].UpdatedAt
			})
			return indexed, nil
		}
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.rebuildProjectIndexLocked()
	sort.Slice(list, func(i, j int) bool {
		return list[i].UpdatedAt > list[j].UpdatedAt
	})
	return list, nil
}

// DeleteProject removes a persisted project.
func (s *StorageService) DeleteProject(projectID string) error {
	if err := validateRecordID(projectID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	target := filepath.Join(s.baseDir, "projects", projectID+".json")
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.removeProjectIndexLocked(projectID)
	return nil
}

func (s *StorageService) readProjectIndexLocked() ([]ProjectRecord, bool) {
	indexPath := filepath.Join(s.baseDir, "projects", "index.json")
	raw, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, false
	}
	var list []ProjectRecord
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, false
	}
	return list, true
}

func (s *StorageService) writeProjectIndexLocked(list []ProjectRecord) {
	indexPath := filepath.Join(s.baseDir, "projects", "index.json")
	if raw, err := json.MarshalIndent(list, "", "  "); err == nil {
		_ = atomicWriteFile(indexPath, raw, 0o644)
	}
}

func (s *StorageService) upsertProjectIndexLocked(project ProjectRecord) {
	list, ok := s.readProjectIndexLocked()
	if !ok {
		list = s.rebuildProjectIndexLocked()
	}
	replaced := false
	for i := range list {
		if list[i].ID == project.ID {
			list[i] = project
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, project)
	}
	s.writeProjectIndexLocked(list)
}

func (s *StorageService) removeProjectIndexLocked(projectID string) {
	list, ok := s.readProjectIndexLocked()
	if !ok {
		return
	}
	filtered := list[:0]
	for _, item := range list {
		if item.ID != projectID {
			filtered = append(filtered, item)
		}
	}
	s.writeProjectIndexLocked(filtered)
}

func (s *StorageService) rebuildProjectIndexLocked() []ProjectRecord {
	entries, err := os.ReadDir(filepath.Join(s.baseDir, "projects"))
	if err != nil {
		return []ProjectRecord{}
	}
	var list []ProjectRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" || entry.Name() == "index.json" {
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
	s.writeProjectIndexLocked(list)
	return list
}

// SaveBatchTask persists a batch task record atomically.
func (s *StorageService) SaveBatchTask(task BatchTaskRecord) error {
	if err := validateRecordID(task.ID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.baseDir, "batch", task.ID+".json")
	return atomicWriteFile(target, raw, 0o644)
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
	return atomicWriteFile(destPath, raw, 0o644)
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
	if err := validateRecordID(detail.Project.ID); err != nil {
		return nil, err
	}
	if err := s.SaveProject(detail.Project, detail.Subtitles); err != nil {
		return nil, err
	}
	return &detail, nil
}
