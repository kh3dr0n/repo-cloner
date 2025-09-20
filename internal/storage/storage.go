package storage

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"

	"repo-cloner/internal/models"
)

type FileStorage struct {
	baseDir string
}

func NewFileStorage(baseDir string) *FileStorage {
	os.MkdirAll(baseDir, 0755)
	os.MkdirAll(filepath.Join(baseDir, "repos"), 0755)
	os.MkdirAll(filepath.Join(baseDir, "archives"), 0755)

	return &FileStorage{
		baseDir: baseDir,
	}
}

func (fs *FileStorage) getMetadataPath() string {
	return filepath.Join(fs.baseDir, "metadata.json")
}

func (fs *FileStorage) loadMetadata() (map[string]*models.Repository, error) {
	repos := make(map[string]*models.Repository)

	data, err := os.ReadFile(fs.getMetadataPath())
	if err != nil {
		if os.IsNotExist(err) {
			return repos, nil
		}
		return nil, err
	}

	err = json.Unmarshal(data, &repos)
	return repos, err
}

func (fs *FileStorage) saveMetadata(repos map[string]*models.Repository) error {
	data, err := json.MarshalIndent(repos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fs.getMetadataPath(), data, 0644)
}

func (fs *FileStorage) generateID(url string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(url)))
}

func (fs *FileStorage) extractRepoName(url string) string {
	parts := strings.Split(strings.TrimSuffix(url, ".git"), "/")
	return parts[len(parts)-1]
}

func (fs *FileStorage) AddRepository(url, name, description string) (*models.Repository, error) {
	repos, err := fs.loadMetadata()
	if err != nil {
		return nil, err
	}

	id := fs.generateID(url)
	if _, exists := repos[id]; exists {
		return nil, fmt.Errorf("repository already exists")
	}

	if name == "" {
		name = fs.extractRepoName(url)
	}

	repo := &models.Repository{
		ID:          id,
		URL:         url,
		Name:        name,
		Description: description,
		LastBackup:  time.Time{},
		Status:      models.StatusPending,
	}

	repos[id] = repo

	if err := fs.saveMetadata(repos); err != nil {
		return nil, err
	}

	return repo, nil
}

func (fs *FileStorage) RemoveRepository(id string) error {
	repos, err := fs.loadMetadata()
	if err != nil {
		return err
	}

	if _, exists := repos[id]; !exists {
		return fmt.Errorf("repository not found")
	}

	delete(repos, id)

	repoPath := filepath.Join(fs.baseDir, "repos", id)
	if err := os.RemoveAll(repoPath); err != nil {
		return err
	}

	archivePath := filepath.Join(fs.baseDir, "archives", id+".zip")
	os.Remove(archivePath)
	archivePath = filepath.Join(fs.baseDir, "archives", id+".tar.gz")
	os.Remove(archivePath)

	return fs.saveMetadata(repos)
}

func (fs *FileStorage) GetRepository(id string) (*models.Repository, error) {
	repos, err := fs.loadMetadata()
	if err != nil {
		return nil, err
	}

	repo, exists := repos[id]
	if !exists {
		return nil, fmt.Errorf("repository not found")
	}

	return repo, nil
}

func (fs *FileStorage) ListRepositories() ([]*models.Repository, error) {
	repos, err := fs.loadMetadata()
	if err != nil {
		return nil, err
	}

	result := make([]*models.Repository, 0, len(repos))
	for _, repo := range repos {
		result = append(result, repo)
	}

	return result, nil
}

func (fs *FileStorage) BackupRepository(id string) error {
	repos, err := fs.loadMetadata()
	if err != nil {
		return err
	}

	repo, exists := repos[id]
	if !exists {
		return fmt.Errorf("repository not found")
	}

	repo.Status = models.StatusCloning
	if err := fs.saveMetadata(repos); err != nil {
		return err
	}

	repoPath := filepath.Join(fs.baseDir, "repos", id)

	var gitRepo *git.Repository
	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		gitRepo, err = git.PlainClone(repoPath, false, &git.CloneOptions{
			URL:      repo.URL,
			Progress: os.Stdout,
		})
	} else {
		repo.Status = models.StatusUpdating
		fs.saveMetadata(repos)

		gitRepo, err = git.PlainOpen(repoPath)
		if err != nil {
			repo.Status = models.StatusError
			fs.saveMetadata(repos)
			return err
		}

		w, err := gitRepo.Worktree()
		if err != nil {
			repo.Status = models.StatusError
			fs.saveMetadata(repos)
			return err
		}

		err = w.Pull(&git.PullOptions{RemoteName: "origin"})
		if err != nil && err != git.NoErrAlreadyUpToDate {
			repo.Status = models.StatusError
			fs.saveMetadata(repos)
			return err
		}
	}

	if err != nil {
		repo.Status = models.StatusError
		fs.saveMetadata(repos)
		return err
	}

	repo.Status = models.StatusReady
	repo.LastBackup = time.Now()

	return fs.saveMetadata(repos)
}

func (fs *FileStorage) CreateArchive(id string, format models.DownloadFormat) (string, error) {
	repo, err := fs.GetRepository(id)
	if err != nil {
		return "", err
	}

	repoPath := filepath.Join(fs.baseDir, "repos", id)
	archiveDir := filepath.Join(fs.baseDir, "archives")

	var archivePath string

	switch format {
	case models.FormatZip:
		archivePath = filepath.Join(archiveDir, fmt.Sprintf("%s.zip", repo.Name))
		err = fs.createZipArchive(repoPath, archivePath)
	case models.FormatTar:
		archivePath = filepath.Join(archiveDir, fmt.Sprintf("%s.tar.gz", repo.Name))
		err = fs.createTarArchive(repoPath, archivePath)
	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return "", err
	}

	return archivePath, nil
}

func (fs *FileStorage) createZipArchive(srcPath, destPath string) error {
	zipFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	return filepath.Walk(srcPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.Contains(path, ".git") {
			return nil
		}

		relPath, err := filepath.Rel(srcPath, path)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		zipFileWriter, err := zipWriter.Create(relPath)
		if err != nil {
			return err
		}

		_, err = io.Copy(zipFileWriter, file)
		return err
	})
}

func (fs *FileStorage) createTarArchive(srcPath, destPath string) error {
	tarFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer tarFile.Close()

	gzipWriter := gzip.NewWriter(tarFile)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	return filepath.Walk(srcPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.Contains(path, ".git") {
			return nil
		}

		relPath, err := filepath.Rel(srcPath, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = relPath

		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}

		if !info.IsDir() {
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()

			_, err = io.Copy(tarWriter, file)
			if err != nil {
				return err
			}
		}

		return nil
	})
}