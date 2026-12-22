package motion

import (
	"fmt"
	"image"

	"gocv.io/x/gocv"
)

func ToGray(src gocv.Mat, dst *gocv.Mat) error {
	err := gocv.CvtColor(src, dst, gocv.ColorBGRToGray)
	if err != nil {
		return fmt.Errorf("failed to convert to grayscale: %w", err)
	}
	return nil
}

func Blur(src gocv.Mat, dst *gocv.Mat) error {
	err := gocv.GaussianBlur(
		src,
		dst,
		image.Pt(21, 21),
		0,
		0,
		gocv.BorderDefault,
	)
	if err != nil {
		return fmt.Errorf("failed to blur frame: %w", err)
	}
	return nil
}

func Difference(prev gocv.Mat, current gocv.Mat, dst *gocv.Mat) error {
	err := gocv.AbsDiff(prev, current, dst)
	if err != nil {
		return fmt.Errorf("failed to calculate frame difference: %w", err)
	}
	return nil
}

func Binarize(src gocv.Mat, dst *gocv.Mat) {
	gocv.Threshold(src, dst, 25, 255, gocv.ThresholdBinary)
}

func ChangedPercent(mask gocv.Mat) float64 {
	changedPixels := gocv.CountNonZero(mask)
	totalPixels := mask.Rows() * mask.Cols()

	if totalPixels == 0 {
		return 0
	}

	return float64(changedPixels) / float64(totalPixels) * 100
}
