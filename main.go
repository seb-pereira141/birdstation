package main

import (
	"fmt"

	"gocv.io/x/gocv"
)

func main() {
	camera, err := gocv.VideoCaptureDevice(0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("Successfully opened camera with index 0")
	}
	defer camera.Close()
	if camera.IsOpened() {
		fmt.Println("Camera opened")
	} else {
		fmt.Println("Error: Camera not opened")
		return
	}
	frame := gocv.NewMat()
	defer frame.Close()
	readOK := camera.Read(&frame)
	if !readOK {
		fmt.Println("Error: Image not captured")
		return
	}
	if frame.Empty() {
		fmt.Println("Error: Frame is empty")
		return
	}
	saved := gocv.IMWrite("first_frame.jpg", frame)
	if !saved {
		fmt.Println("Error: Failed to save image")
		return
	}
	fmt.Println("Image saved at first_frame.jpg")
}
