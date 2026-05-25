package thumbs

import (
	"crypto/sha256"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/disintegration/imaging"
)

func CachePath(cacheDir, sourcePath string) string {
	h := fmt.Sprintf("%x", sha256.Sum256([]byte(sourcePath)))
	return filepath.Join(cacheDir, h[:2], h+".jpg")
}

func IsCached(cachePath, sourcePath string) (bool, error) {
	cacheInfo, err := os.Stat(cachePath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	srcInfo, err := os.Stat(sourcePath)
	if err != nil {
		return false, err
	}
	return cacheInfo.ModTime().After(srcInfo.ModTime()), nil
}

func Generate(sourcePath, cachePath string) (retErr error) {
	defer func() {
		if r := recover(); r != nil {
			retErr = fmt.Errorf("thumbnail panic for %s: %v", sourcePath, r)
		}
	}()

	src, err := imaging.Open(sourcePath, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("open image: %w", err)
	}

	thumb := imaging.Fit(src, 320, 240, imaging.Lanczos)

	if err := os.MkdirAll(filepath.Dir(cachePath), 0755); err != nil {
		return err
	}

	f, err := os.Create(cachePath)
	if err != nil {
		return err
	}
	defer f.Close()

	return jpeg.Encode(f, thumb, &jpeg.Options{Quality: 85})
}
