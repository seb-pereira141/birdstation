package main

import (
	"fmt"

	"gocv.io/x/gocv"
)

func main() {
	camera, err := gocv.VideoCaptureDeviceWithAPI(0, gocv.VideoCaptureDshow)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer camera.Close()
	if !camera.IsOpened() {
		fmt.Println("Error: Camera not opened")
		return
	}
	fmt.Println("Camera succesfully opened")
	camera.Set(gocv.VideoCaptureFrameWidth, 1920)
	camera.Set(gocv.VideoCaptureFrameHeight, 1080)
	camera.Set(gocv.VideoCaptureFPS, 30)
	// Set FOURCC last because DirectShow may reset it
	// when changing other capture properties.
	camera.Set(gocv.VideoCaptureFOURCC, camera.ToCodec("MJPG"))
	frame := gocv.NewMat()
	defer frame.Close()
	for i := 0; i < 30; i++ {
		readOK := camera.Read(&frame)
		if !readOK {
			fmt.Println("Error: Image not captured")
			return
		}
	}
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
