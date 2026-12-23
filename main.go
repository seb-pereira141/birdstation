package main

import (
	"fmt"
	"os"

	"github.com/seb-pereira141/birdstation/capture"
	"github.com/seb-pereira141/birdstation/config"
	"github.com/seb-pereira141/birdstation/motion"
	"github.com/seb-pereira141/birdstation/snapshot"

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
	fmt.Println("Camera successfully opened")

	frame := gocv.NewMat()
	defer frame.Close()

	window := gocv.NewWindow("Birdstation")
	defer window.Close()

	detector := motion.NewDetector()
	defer detector.Close()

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

		detected, changedPercent, err := detector.Detect(frame)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if detected {
			fmt.Printf("Motion detected: %.3f%%\n", changedPercent)
		}

		err = window.IMShow(frame)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		key = window.WaitKey(1)

		if key == 's' {
			path, err := snapshot.Save(frame, usbCfg.Name, "photos")
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Snapshot saved to", path)
			}
		}
	}
}
