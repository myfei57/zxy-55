package light

type Output struct {
	LightID    string
	Brightness int
	ColorTemp  int
	Pan        float64
	Tilt       float64
}

func (o Output) BrightnessPercent() float64 {
	return float64(o.Brightness) / 100.0
}
