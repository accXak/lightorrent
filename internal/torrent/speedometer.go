package torrent

import (
	"math"
	"time"
)

type Speedometer struct {
	lastTick  time.Time
	lastBytes int64
	speed     float64
	alphaUp   float64
	alphaDown float64
	zeroTicks int
}

func NewSpeedometer() *Speedometer {
	return &Speedometer{
		alphaUp:   0.35,
		alphaDown: 0.75,
	}
}

func (s *Speedometer) Update(currentBytes int64) int64 {
	now := time.Now()

	if !s.lastTick.IsZero() {
		elapsed := now.Sub(s.lastTick).Seconds()
		if elapsed > 0 {
			diff := currentBytes - s.lastBytes
			if diff >= 0 {
				instant := float64(diff) / elapsed

				if diff == 0 {
					s.zeroTicks++
				} else {
					s.zeroTicks = 0
				}

				if s.zeroTicks >= 2 {
					s.speed = 0
				} else {
					alpha := s.alphaUp
					if instant < s.speed {
						alpha = s.alphaDown
					}
					s.speed = s.speed*(1-alpha) + instant*alpha

					if instant == 0 && s.speed < 10 {
						s.speed = 0
					}
				}
			} else {
				s.speed = 0
				s.zeroTicks = 0
			}
		}
	}

	s.lastBytes = currentBytes
	s.lastTick = now

	return s.Speed()
}

func (s *Speedometer) Speed() int64 {
	return int64(math.Round(s.speed))
}

func (s *Speedometer) Reset() {
	s.speed = 0
	s.lastBytes = 0
	s.lastTick = time.Time{}
	s.zeroTicks = 0
}
