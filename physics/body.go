package physics

// Body is a celestial body. All values are SI: metres, seconds, radians.
type Body struct {
	Name             string  `json:"name"`
	Parent           string  `json:"parent"`            // "" for the root star
	Mu               float64 `json:"mu"`                // m^3/s^2
	Radius           float64 `json:"radius"`            // m
	OrbitRadius      float64 `json:"orbit_radius"`      // m, around Parent (0 for the root)
	AngleAtEpoch     float64 `json:"angle_at_epoch"`    // rad, position along its orbit at t = 0
	AtmosphereHeight float64 `json:"atmosphere_height"` // m, 0 if none
}

// World is a complete star system plus its calendar.
type World struct {
	Name       string  `json:"name"`
	DayLength  float64 `json:"day_length"`  // s
	YearLength float64 `json:"year_length"` // s
	Bodies     []Body  `json:"bodies"`
}
