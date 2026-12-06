package helpers

func ConvFloat64PtrTo32(p *float64) *float32 {
	if p == nil {
		return nil
	}

	f := *p
	f32 := float32(f)

	return &f32
}
