package dashboard

import (
	"fmt"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db/repository"
	"github.com/user/stl-dashboard/internal/thumbs"
)

// Card is a project thumbnail card shown in the GridView.
type Card struct {
	Box      *gtk.Box
	picture  *gtk.Picture
	overlay  *gtk.Overlay
	checkImg *gtk.Image
	nameLabel *gtk.Label
	progressBar *gtk.Label
}

func NewCard() *Card {
	c := &Card{}

	c.Box = gtk.NewBox(gtk.OrientationVertical, 0)
	c.Box.AddCSSClass("card")

	// Thumbnail overlay
	c.picture = gtk.NewPicture()
	c.picture.SetCanShrink(true)
	c.picture.SetContentFit(gtk.ContentFitCover)
	c.picture.SetSizeRequest(200, 150)

	c.checkImg = gtk.NewImageFromIconName("emblem-ok-symbolic")
	c.checkImg.SetPixelSize(48)
	c.checkImg.AddCSSClass("card-check")
	c.checkImg.SetHAlign(gtk.AlignCenter)
	c.checkImg.SetVAlign(gtk.AlignCenter)

	c.overlay = gtk.NewOverlay()
	c.overlay.SetChild(c.picture)
	c.overlay.AddOverlay(c.checkImg)
	c.Box.Append(c.overlay)

	// Info section
	infoBox := gtk.NewBox(gtk.OrientationVertical, 4)
	infoBox.SetMarginTop(8)
	infoBox.SetMarginBottom(8)
	infoBox.SetMarginStart(8)
	infoBox.SetMarginEnd(8)

	c.nameLabel = gtk.NewLabel("")
	c.nameLabel.SetEllipsize(3) // PangoEllipsizeEnd
	c.nameLabel.SetHAlign(gtk.AlignStart)
	c.nameLabel.AddCSSClass("heading")
	infoBox.Append(c.nameLabel)

	c.progressBar = gtk.NewLabel("")
	c.progressBar.SetHAlign(gtk.AlignStart)
	c.progressBar.AddCSSClass("caption")
	infoBox.Append(c.progressBar)

	c.Box.Append(infoBox)

	return c
}

func (c *Card) Bind(p repository.Project, svc *thumbs.Service) {
	c.nameLabel.SetText(p.Name)

	if p.TotalParts == 0 {
		c.progressBar.SetText("No parts")
		c.progressBar.SetVisible(false)
	} else if p.IsComplete() {
		c.progressBar.SetText("Complete")
		c.progressBar.SetVisible(true)
	} else {
		pct := int(p.PrintProgress() * 100)
		c.progressBar.SetText(fmt.Sprintf("%d%%  ·  %d / %d parts", pct, p.PrintedParts, p.TotalParts))
		c.progressBar.SetVisible(true)
	}

	c.checkImg.SetVisible(p.IsComplete())

	// Thumbnail
	c.picture.SetFilename("")
	if p.ThumbnailPath != "" && svc != nil {
		svc.Request(thumbs.Request{
			SourcePath: p.ThumbnailPath,
			OnComplete: func(cachePath string) {
				c.picture.SetFilename(cachePath)
			},
			OnError: func(err error) {
				c.picture.SetFilename("")
			},
		})
	}
}

func (c *Card) Unbind() {
	c.nameLabel.SetText("")
	c.progressBar.SetText("")
	c.picture.SetFilename("")
	c.checkImg.SetVisible(false)
}
