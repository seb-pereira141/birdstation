package snapshot

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"gocv.io/x/gocv"
)

func Save(frame gocv.Mat, cameraName string, dir string) (string, error) {
	timestamp := time.Now().Format("2006-01-02_15-04-05.000")
	filename := fmt.Sprintf("%s_%s.jpg", cameraName, timestamp)
	path := filepath.Join(dir, filename)
	captureOK := gocv.IMWrite(path, frame)
	if !captureOK {
		return "", errors.New("failed to save snapshot")
	}
	return path, nil
}
