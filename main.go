package main

import (
	"fmt"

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
