package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	window := gocv.NewWindow("Birdstation")
	defer window.Close()
	err = os.MkdirAll("photos", 0755)
	if err != nil {
		fmt.Println("Error: failed to create directory")
		return
	}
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
			timestamp := time.Now().Format("2006-01-02_15-04-05.000")
			filename := fmt.Sprintf("%s_%s.jpg", usbCfg.Name, timestamp)
			path := filepath.Join("photos", filename)
			captureOK := gocv.IMWrite(path, frame)
			if captureOK {
				fmt.Println("Snapshot captured to", path)
			} else {
				fmt.Println("Snapshot error")
			}
		}
	}

}
