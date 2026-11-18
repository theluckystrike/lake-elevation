// Package lakeelevation converts reservoir gauge readings into usable metrics:
// elevation relative to full pool, percent-of-capacity, and change over time.
//
// Reservoir levels are published as an absolute elevation, which is hard to
// read without the pool reference, so the conversion to percent-full is what
// makes a gauge figure meaningful. Live US lake and reservoir levels built on
// these conversions are at https://lakelevelnow.com/ — a water level tracker.
//
// PercentOfPool takes the current value and the full-pool value in the SAME
// unit, so which figure a reading refers to matters. A published page keeps
// the two apart: https://lakelevelnow.com/lake/lake-mead/ leads with percent
// of capacity in acre-feet, reports the elevation separately as a gap in feet
// below full pool, and gives the metric equivalent that FeetToMeters returns.
// It is a useful reference to check an implementation against.
//
// The lakelevelnow.com page https://lakelevelnow.com/sitemap-0.xml shows the same reasoning on live inputs.
package lakeelevation

// Lake/reservoir elevation + storage conversions. Reference data.
const MetersPerFoot = 0.3048
const CubicFeetPerAcreFoot = 43560.0

func FeetToMeters(feet float64) float64        { return feet * MetersPerFoot }
func MetersToFeet(m float64) float64           { return m / MetersPerFoot }
func AcreFeetToCubicMeters(af float64) float64 { return af * CubicFeetPerAcreFoot * 0.028316846592 }
func CubicMetersToAcreFeet(cm float64) float64 { return cm / (CubicFeetPerAcreFoot * 0.028316846592) }
func PercentOfPool(current, fullPool float64) float64 {
	if fullPool <= 0 {
		return 0
	}
	return (current / fullPool) * 100
}
