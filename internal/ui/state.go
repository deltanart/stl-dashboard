package ui

import (
	"github.com/user/stl-dashboard/internal/config"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/scanner"
	"github.com/user/stl-dashboard/internal/thumbs"
)

type AppState struct {
	DB      *db.Database
	Scanner *scanner.Scanner
	Thumbs  *thumbs.Service
	Config  *config.Config
}
