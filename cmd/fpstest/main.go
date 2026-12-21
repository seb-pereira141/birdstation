package main

import (
	"fmt"
	"time"

	"github.com/seb-pereira141/birdstation/capture"
	"github.com/seb-pereira141/birdstation/config"
	"gocv.io/x/gocv"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Println("Error of loading config:", err)
		return
	}
	usbCfg, err := cfg.GetUSBCamera("usb1")
	if err != nil {
		fmt.Println(err)
		return
	}
	camera, err := capture.OpenUSB(usbCfg)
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
	fmt.Println("Requested resolution:", usbCfg.FrameWidth, "x", usbCfg.FrameHeight)
	fmt.Println("Actual frame resolution:", frame.Cols(), "x", frame.Rows())
	fmt.Println(fps, "FPS (frameCount/elapsed)")
	fmt.Println(camera.Get(gocv.VideoCaptureFPS), "FPS (get gocv)")
	fmt.Println("Codec:", camera.CodecString())
	fmt.Println("")
	fmt.Println("Image saved at first_frame.jpg")
}
