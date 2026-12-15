package main

import (
	"fmt"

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
	window := gocv.NewWindow("Birdstation")
	defer window.Close()
	var key int
	for key != 'q' {
		readOK := camera.Read(&frame)
		if !readOK {
			fmt.Println("Error: Image not captured")
			return
		}
		if frame.Empty() {
			fmt.Println("Error: Image not captured")
			return
		}
		err := window.IMShow(frame)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		key = window.WaitKey(1)
		if key == 's' {
			captureOK := gocv.IMWrite("snapshot.jpg", frame)
			if captureOK {
				fmt.Println("Snapshot captured as snapshot.jpg")
			} else {
				fmt.Println("Snapshot error")
			}
		}
	}

}
