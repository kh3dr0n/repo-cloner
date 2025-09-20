package scheduler

import (
	"log"
	"time"

	"github.com/robfig/cron/v3"

	"repo-cloner/internal/storage"
)

type Scheduler struct {
	storage *storage.FileStorage
	cron    *cron.Cron
}

func NewScheduler(storage *storage.FileStorage) *Scheduler {
	return &Scheduler{
		storage: storage,
		cron:    cron.New(),
	}
}

func (s *Scheduler) Start() {
	s.cron.AddFunc("0 */8 * * *", s.refreshAllRepos)
	s.cron.Start()
	log.Println("Scheduler started - will refresh repos every 8 hours")
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("Scheduler stopped")
}

func (s *Scheduler) refreshAllRepos() {
	log.Println("Starting scheduled refresh of all repositories")

	repos, err := s.storage.ListRepositories()
	if err != nil {
		log.Printf("Error listing repositories: %v", err)
		return
	}

	for _, repo := range repos {
		if repo.Status == "ready" || repo.Status == "error" {
			go s.BackupRepository(repo.ID)
			time.Sleep(1 * time.Second)
		}
	}

	log.Printf("Scheduled refresh initiated for %d repositories", len(repos))
}

func (s *Scheduler) BackupRepository(repoID string) {
	log.Printf("Starting backup for repository: %s", repoID)

	if err := s.storage.BackupRepository(repoID); err != nil {
		log.Printf("Error backing up repository %s: %v", repoID, err)
	} else {
		log.Printf("Successfully backed up repository: %s", repoID)
	}
}