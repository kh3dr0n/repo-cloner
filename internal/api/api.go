package api

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"repo-cloner/internal/models"
	"repo-cloner/internal/scheduler"
	"repo-cloner/internal/storage"
)

type API struct {
	storage   *storage.FileStorage
	scheduler *scheduler.Scheduler
	router    *gin.Engine
}

func NewAPI(storage *storage.FileStorage, scheduler *scheduler.Scheduler) *API {
	api := &API{
		storage:   storage,
		scheduler: scheduler,
		router:    gin.Default(),
	}

	api.setupRoutes()
	return api
}

func (a *API) setupRoutes() {
	// Serve static files (React app)
	a.router.Static("/static", "./web/build/static")
	a.router.StaticFile("/favicon.ico", "./web/build/favicon.ico")
	a.router.StaticFile("/manifest.json", "./web/build/manifest.json")

	// API routes
	v1 := a.router.Group("/api/v1")
	{
		v1.GET("/repos", a.listRepos)
		v1.POST("/repos", a.addRepo)
		v1.DELETE("/repos/:id", a.removeRepo)
		v1.GET("/repos/:id", a.getRepo)
		v1.GET("/repos/:id/download/:format", a.downloadRepo)
		v1.POST("/repos/:id/backup", a.triggerBackup)
	}

	a.router.GET("/health", a.health)

	// Serve React app for all other routes (SPA fallback)
	a.router.NoRoute(a.serveReactApp)
}

func (a *API) Start(addr string) error {
	return a.router.Run(addr)
}

func (a *API) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "repo-cloner",
	})
}

func (a *API) listRepos(c *gin.Context) {
	repos, err := a.storage.ListRepositories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"repositories": repos})
}

func (a *API) addRepo(c *gin.Context) {
	var req models.AddRepoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	repo, err := a.storage.AddRepository(req.URL, req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	go a.scheduler.BackupRepository(repo.ID)

	c.JSON(http.StatusCreated, repo)
}

func (a *API) removeRepo(c *gin.Context) {
	id := c.Param("id")
	if err := a.storage.RemoveRepository(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "repository removed successfully"})
}

func (a *API) getRepo(c *gin.Context) {
	id := c.Param("id")
	repo, err := a.storage.GetRepository(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}

	c.JSON(http.StatusOK, repo)
}

func (a *API) downloadRepo(c *gin.Context) {
	id := c.Param("id")
	format := c.Param("format")

	if format != "zip" && format != "tar" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format must be 'zip' or 'tar'"})
		return
	}

	repo, err := a.storage.GetRepository(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}

	if repo.Status != models.StatusReady {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repository not ready for download"})
		return
	}

	archivePath, err := a.storage.CreateArchive(id, models.DownloadFormat(format))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	filename := filepath.Base(archivePath)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(archivePath)
}

func (a *API) triggerBackup(c *gin.Context) {
	id := c.Param("id")

	repo, err := a.storage.GetRepository(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}

	go a.scheduler.BackupRepository(id)

	c.JSON(http.StatusAccepted, gin.H{
		"message": "backup triggered",
		"repository": repo,
	})
}

func (a *API) serveReactApp(c *gin.Context) {
	c.File("./web/build/index.html")
}