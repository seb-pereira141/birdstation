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
