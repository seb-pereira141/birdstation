package motion

import (
	"fmt"

	"gocv.io/x/gocv"
)

func ToGray(src gocv.Mat, dst *gocv.Mat) error {
	err := gocv.CvtColor(src, dst, gocv.ColorBGRToGray)
	if err != nil {
		return fmt.Errorf("failed to convert to grayscale: %w", err)
	}
	return nil
}
