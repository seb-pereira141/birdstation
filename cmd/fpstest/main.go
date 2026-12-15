package main

import (
	"fmt"
	"time"

	"github.com/seb-pereira141/birdstation/capture"
	"gocv.io/x/gocv"
)

func main() {
	cfg := capture.USBConfig{
		Name:         "usb1",
		DeviceIndex:  0,
		VideoBackend: gocv.VideoCaptureDshow,
		FrameWidth:   1920,
		FrameHeight:  1080,
		FPS:          30,
		CodecFOURCC:  "MJPG",
	}
	camera, err := capture.OpenUSB(cfg)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer camera.Close()
	err = capture.WarmUp(camera)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Camera succesfully opened")
	frame := gocv.NewMat()
	defer frame.Close()
	startCapture := time.Now()
	elapsed := time.Since(startCapture)
	frameCount := 0
	for elapsed < 10*time.Second {
		readOK := camera.Read(&frame)
		if !readOK {
			fmt.Println("Error: Image not captured")
			return
		}
		if frame.Empty() {
			fmt.Println("Error: Image not captured")
			return
		}
		frameCount++
		elapsed = time.Since(startCapture)
	}
	fps := float64(frameCount) / elapsed.Seconds()

	saved := gocv.IMWrite("first_frame.jpg", frame)
	if !saved {
		fmt.Println("Error: Failed to save image")
		return
	}
	fmt.Println("")
	fmt.Println("Requested resolution: 1920 x 1080")
	fmt.Println("Actual frame resolution:", frame.Cols(), "x", frame.Rows())
	fmt.Println(fps, "FPS (frameCount/elapsed)")
	fmt.Println(camera.Get(gocv.VideoCaptureFPS), "FPS (get gocv)")
	fmt.Println("Codec:", camera.CodecString())
	fmt.Println("")
	fmt.Println("Image saved at first_frame.jpg")
}
