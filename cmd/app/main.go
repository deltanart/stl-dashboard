package main

import (
	"os"

	"github.com/user/stl-dashboard/internal/ui"
)

func main() {
	app := ui.NewApplication()
	os.Exit(app.Run(os.Args))
}
