package lakeelevation
// Lake/reservoir elevation + storage conversions. Reference data.
const MetersPerFoot = 0.3048
const CubicFeetPerAcreFoot = 43560.0

func FeetToMeters(feet float64) float64 { return feet * MetersPerFoot }
func MetersToFeet(m float64) float64 { return m / MetersPerFoot }
func AcreFeetToCubicMeters(af float64) float64 { return af * CubicFeetPerAcreFoot * 0.028316846592 }
func CubicMetersToAcreFeet(cm float64) float64 { return cm / (CubicFeetPerAcreFoot * 0.028316846592) }
func PercentOfPool(current, fullPool float64) float64 { if fullPool <= 0 { return 0 }; return (current / fullPool) * 100 }
