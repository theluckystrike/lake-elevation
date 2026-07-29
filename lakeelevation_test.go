package lakeelevation

import "testing"
import "math"

func TestFeetMeters(t *testing.T) {
	if math.Abs(FeetToMeters(100)-30.48) > 0.001 {
		t.Fail()
	}
}
func TestAcreFeet(t *testing.T) {
	if math.Abs(CubicMetersToAcreFeet(AcreFeetToCubicMeters(100))-100) > 0.01 {
		t.Fail()
	}
}
func TestPool(t *testing.T) {
	if math.Abs(PercentOfPool(950, 1000)-95) > 0.001 {
		t.Fail()
	}
}
