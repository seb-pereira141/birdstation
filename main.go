package main

import (
	"fmt"
	"time"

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
