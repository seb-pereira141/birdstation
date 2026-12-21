package capture

import (
	"errors"

	"gocv.io/x/gocv"
)

type USBConfig struct {
	Name         string               `json:"name"`
	DeviceIndex  int                  `json:"device_index"`
	VideoBackend gocv.VideoCaptureAPI `json:"video_backend"`
	FrameWidth   int                  `json:"frame_width"`
	FrameHeight  int                  `json:"frame_height"`
	FPS          int                  `json:"fps"`
	CodecFOURCC  string               `json:"codec"`
}

func (cfg USBConfig) Validate() error {
	if cfg.Name == "" {
		return errors.New("empty name")
	}
	if cfg.DeviceIndex < 0 {
		return errors.New("invalid device index")
	}
	if cfg.FrameHeight <= 0 {
		return errors.New("invalid frame height")
	}
	if cfg.FrameWidth <= 0 {
		return errors.New("invalid frame width")
	}
	if cfg.FPS <= 0 {
		return errors.New("invalid FPS")
	}
	if len(cfg.CodecFOURCC) != 4 {
		return errors.New("invalid FOURCC")
	}
	for _, r := range cfg.CodecFOURCC {
		if r > 127 {
			return errors.New("invalid codecFOURCC")
		}
	}
	return nil
}

func OpenUSB(cfg USBConfig) (*gocv.VideoCapture, error) {
	camera, err := gocv.VideoCaptureDeviceWithAPI(cfg.DeviceIndex, cfg.VideoBackend)
	if err != nil {
		camera.Close()
		return nil, err
	}
	if !camera.IsOpened() {
		camera.Close()
		return nil, errors.New("camera is not opened")
	}
	camera.Set(gocv.VideoCaptureFrameWidth, float64(cfg.FrameWidth))
	camera.Set(gocv.VideoCaptureFrameHeight, float64(cfg.FrameHeight))
	camera.Set(gocv.VideoCaptureFPS, float64(cfg.FPS))
	// Set FOURCC last because DirectShow may reset it
	// when changing other capture properties.
	camera.Set(gocv.VideoCaptureFOURCC, camera.ToCodec(cfg.CodecFOURCC))
	return camera, nil
}

// WarmUp discards initial frames to allow the camera's
// automatic exposure and white balance to stabilize.
func WarmUp(camera *gocv.VideoCapture) error {
	// Empirically determined for the current USB camera.
	const warmUpFrames = 30
	frame := gocv.NewMat()
	defer frame.Close()
	for range warmUpFrames {
		readOK := camera.Read(&frame)
		if !readOK {
			return errors.New("failed to capture frame during camera warm-up")
		}
		if frame.Empty() {
			return errors.New("empty frame during camera warm-up")
		}
	}
	return nil
}
