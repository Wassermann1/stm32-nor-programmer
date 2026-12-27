package flashops

import (
	"fmt"
	"time"
)

type Progress struct {
	Fraction float64
	Status   string
}

func ReadProgress(read, capacity int, elapsed time.Duration) Progress {
	return transferProgress(read, capacity, read, elapsed)
}

func WriteProgress(written, total, delta int, elapsed time.Duration) Progress {
	return transferProgress(written, total, delta, elapsed)
}

func transferProgress(written, total, delta int, elapsed time.Duration) Progress {
	var speed, fraction float64
	if elapsed > 0 {
		speed = float64(delta) / elapsed.Seconds() / 1024
	}
	if total > 0 {
		fraction = float64(written) / float64(total)
	}
	return Progress{
		Fraction: fraction,
		Status:   fmt.Sprintf("%.1f KB/s • %d / %d bytes", speed, written, total),
	}
}
