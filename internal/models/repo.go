package models

import "time"

type Repository struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	LastBackup  time.Time `json:"last_backup"`
	Status      string    `json:"status"`
}

type AddRepoRequest struct {
	URL         string `json:"url" binding:"required"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type DownloadFormat string

const (
	FormatZip DownloadFormat = "zip"
	FormatTar DownloadFormat = "tar"
)

const (
	StatusPending  = "pending"
	StatusCloning  = "cloning"
	StatusReady    = "ready"
	StatusError    = "error"
	StatusUpdating = "updating"
)