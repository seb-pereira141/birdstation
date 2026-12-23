package motion

import (
	"errors"
	"fmt"
	"image"

	"gocv.io/x/gocv"
)

type Detector struct {
	grayFrame              gocv.Mat
	prevFrame              gocv.Mat
	diffFrame              gocv.Mat
	blurKernelSize         int
	binarizeThreshold      float32
	motionThresholdPercent float64
}

func NewDetector() *Detector {
	return &Detector{
		grayFrame:              gocv.NewMat(),
		prevFrame:              gocv.NewMat(),
		diffFrame:              gocv.NewMat(),
		blurKernelSize:         21,
		binarizeThreshold:      25,
		motionThresholdPercent: 0.1,
	}
}

func (det *Detector) Close() error {
	return errors.Join(
		det.grayFrame.Close(),
		det.prevFrame.Close(),
		det.diffFrame.Close(),
	)
}

func (det *Detector) Detect(frame gocv.Mat) (bool, float64, error) {
	err := toGray(frame, &det.grayFrame)
	if err != nil {
		return false, 0, err
	}

	err = det.blur()
	if err != nil {
		return false, 0, err
	}

	if det.prevFrame.Empty() {
		err = det.grayFrame.CopyTo(&det.prevFrame)
		if err != nil {
			return false, 0, fmt.Errorf("failed to copy frame: %w", err)
		}
		return false, 0, nil
	}

	err = difference(det.prevFrame, det.grayFrame, &det.diffFrame)
	if err != nil {
		return false, 0, err
	}

	det.binarize()

	percent := changedPercent(det.diffFrame)

	err = det.grayFrame.CopyTo(&det.prevFrame)
	if err != nil {
		return false, 0, fmt.Errorf("failed to copy frame: %w", err)
	}

	detected := percent >= det.motionThresholdPercent

	return detected, percent, nil
}

func toGray(src gocv.Mat, dst *gocv.Mat) error {
	err := gocv.CvtColor(src, dst, gocv.ColorBGRToGray)
	if err != nil {
		return fmt.Errorf("failed to convert to grayscale: %w", err)
	}
	return nil
}

func (det *Detector) blur() error {
	err := gocv.GaussianBlur(
		det.grayFrame,
		&det.grayFrame,
		image.Pt(det.blurKernelSize, det.blurKernelSize),
		0,
		0,
		gocv.BorderDefault,
	)
	if err != nil {
		return fmt.Errorf("failed to blur frame: %w", err)
	}
	return nil
}

func difference(prev, current gocv.Mat, dst *gocv.Mat) error {
	err := gocv.AbsDiff(prev, current, dst)
	if err != nil {
		return fmt.Errorf("failed to calculate frame difference: %w", err)
	}
	return nil
}

func (det *Detector) binarize() {
	gocv.Threshold(
		det.diffFrame,
		&det.diffFrame,
		det.binarizeThreshold,
		255,
		gocv.ThresholdBinary,
	)
}

func changedPercent(mask gocv.Mat) float64 {
	totalPixels := mask.Rows() * mask.Cols()
	if totalPixels == 0 {
		return 0
	}

	changedPixels := gocv.CountNonZero(mask)

	return float64(changedPixels) / float64(totalPixels) * 100
}
