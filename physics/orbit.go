package physics

import (
	"math"
)

// ---------------------------------------------------------------
// All inputs and outputs are SI (metres, seconds, m/s).
// ---------------------------------------------------------------

// CircularSpeed returns the speed of a circular orbit of radius r
// (measured from the centre of the body with gravitational parameter mu).
func CircularSpeed(mu float64, r float64) float64 { return math.Sqrt(mu / r) }

// VisViva returns the speed at distance r on an orbit with
// semi-major axis a around a body with gravitational parameter mu.
func VisViva(mu float64, r float64, a float64) float64 { return math.Sqrt(mu * ((2 / r) - (1 / a))) }

// Orbit Period returns the time taken for a body to complete one full orbit
func OrbitPeriod(mu float64, a float64) float64 {
	constant := 2 * math.Pi
	return constant * math.Sqrt((a*a*a)/mu)

}

// Hohmann Transfer : this one calculates the del v needed to raise orbit if we are like using circular orbits
func HohmannTransfer(mu float64, r1 float64, r2 float64) map[string]float64 {
	h_map := map[string]float64{}
	delv1 := VisViva(mu, r1, (r1+r2)/2) - CircularSpeed(mu, r1)
	h_map["a_t"] = (r1 + r2) / 2
	h_map["del_v1"] = delv1
	delv2 := CircularSpeed(mu, r2) - VisViva(mu, r2, (r1+r2)/2)
	h_map["del_v2"] = delv2
	h_map["Total_delv"] = math.Abs(delv1 + delv2)
	h_map["time"] = OrbitPeriod(mu, (r1+r2)/2) / 2
	return h_map
}

// retursn the transfer angle required on the transfer window
func PhaseAngle(r1 float64, r2 float64) float64 {
	diff := (r1 + r2) / (2 * r2)
	return math.Pi * (1 - math.Sqrt(diff*diff*diff))
}

// NextWindow returns the time of the first transfer window
func NextWindow(now, theta1, theta2, n1, n2, phi float64) float64 {
	delTheta := theta2 - theta1
	t0 := (phi - delTheta) / (n2 - n1)       // one window (may be past or far future)
	synodic := 2 * math.Pi / math.Abs(n1-n2) // time between windows
	wait := math.Mod(t0-now, synodic)
	if wait < 0 {
		wait += synodic
	}
	return now + wait
}
func HyperbolicSpeed(mu float64, r_park float64, vinf float64) float64 {
	return math.Sqrt((vinf * vinf) + (2 * (mu / r_park)))
}
func CalculateTransferdelv(mu float64, vinf float64, atm_height float64, body_radius float64) float64 {
	r_park := body_radius + atm_height + 10000.00
	speedreq := HyperbolicSpeed(mu, r_park, vinf)
	current := CircularSpeed(mu, r_park)
	return speedreq - current
}

// returns capture delv
func CaptureDelv(mu float64, rp float64, vinf float64) float64 {
	vhyp := math.Sqrt((vinf * vinf) + ((2 * mu) / rp))
	circV := math.Sqrt(mu / rp)
	return vhyp - circV
}
