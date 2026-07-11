package main

import (
	"context"

	"dmuler/internal/models"
	"dmuler/internal/reviewer"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// AnalyzeProject calls the reviewer to analyze a Mule project
func (a *App) AnalyzeProject(projectPath string) ([]models.Finding, error) {
	return reviewer.ReviewProject(projectPath)
}

// SelectDirectory opens a directory picker dialog
func (a *App) SelectDirectory() (string, error) {
	result, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Mule Project Folder",
	})
	return result, err
}
