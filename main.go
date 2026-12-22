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

	grayFrame := gocv.NewMat()
	defer grayFrame.Close()

	prevFrame := gocv.NewMat()
	defer prevFrame.Close()

	diffFrame := gocv.NewMat()
	defer diffFrame.Close()

	err = os.MkdirAll("photos", 0755)
	if err != nil {
		fmt.Println("Error: failed to create directory")
		return
	}

	const motionThresholdPercent = 0.1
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

		err = motion.ToGray(frame, &grayFrame)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		err = motion.Blur(grayFrame, &grayFrame)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if !prevFrame.Empty() {
			err = motion.Difference(prevFrame, grayFrame, &diffFrame)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			motion.Binarize(diffFrame, &diffFrame)

			changedPercent := motion.ChangedPercent(diffFrame)

			if changedPercent >= motionThresholdPercent {
				fmt.Printf("Motion detected: %.3f%%\n", changedPercent)
			}

			err = window.IMShow(diffFrame)
		} else {
			err = window.IMShow(grayFrame)
		}

		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		err = grayFrame.CopyTo(&prevFrame)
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
