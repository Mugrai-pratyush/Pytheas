package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"strconv"
	"strings"

	"pytheas/physics"
)

const (
	worldFile    = "world.json"
	templateFile = "world.template.json"
)

const banner = `
     ____    __    __      _______       __   __      ______       ___       ______
    /*__*\   \*\  /*/     /* * * */     /*/  /*/     /*____/      /* *|     /*____/
   /*/_/*/    \*\/*/        /*/        /*/__/*/     /*/___       /*/|*|     \*\___
  /*____/      \**/        /*/        /* __ */     /*____/      /*___*|      \___*\
 /*/           /*/        /*/        /*/  /*/     /*/____      /*/  |*|    ____/**/
/*/           /*/        /*/        /*/  /*/     /* * * /     /*/   |*|   /* * * /
                                                                              v0.1
`

type shell struct {
	world *physics.World
}

func main() {
	fmt.Print(banner)

	w, err := physics.LoadWorld(worldFile)
	if errors.Is(err, fs.ErrNotExist) {
		firstRun()
		os.Exit(1)
	}
	if err != nil {
		fmt.Printf("  ✗ %s is invalid: %v\n", worldFile, err)
		fmt.Println("    fix the file and run again")
		os.Exit(1)
	}

	sh := &shell{world: w}
	fmt.Printf("        world: %s · %d bodies\n", w.Name, len(w.Bodies))
	fmt.Println("        type 'help' for commands")
	fmt.Println()

	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pytheas> ")
		if !in.Scan() {
			fmt.Println()
			return
		}
		args := strings.Fields(in.Text())
		if len(args) == 0 {
			continue
		}
		if quit := sh.dispatch(args[0], args[1:]); quit {
			return
		}
	}
}

// firstRun explains the world file format and writes a template to copy.
func firstRun() {
	fmt.Printf("  no %s found in this folder.\n\n", worldFile)
	if err := physics.SaveWorld(templateFile, exampleWorld()); err != nil {
		fmt.Println("  ✗ could not write template:", err)
	} else {
		fmt.Printf("  wrote %s as an example (Sun, Earth, Mars).\n", templateFile)
	}
	fmt.Printf(`  copy it to %s, edit it to describe your world, and run again.

  format (all SI units: metres, seconds, radians, m³/s²):
    name, day_length (s), year_length (s), bodies: [
      { name, parent ("" for the star), mu, radius,
        orbit_radius (around parent), angle_at_epoch, atmosphere_height }
    ]
  exactly one body must have no parent.
`, worldFile)
}

func exampleWorld() *physics.World {
	return &physics.World{
		Name:       "Inner Solar System (circularised)",
		DayLength:  86_400,
		YearLength: 31_557_600,
		Bodies: []physics.Body{
			{Name: "Sun", Mu: 1.32712440018e20, Radius: 6.957e8},
			{Name: "Earth", Parent: "Sun", Mu: 3.986004418e14, Radius: 6.371e6,
				OrbitRadius: 1.496e11, AngleAtEpoch: 0, AtmosphereHeight: 100_000},
			{Name: "Mars", Parent: "Sun", Mu: 4.282837e13, Radius: 3.3895e6,
				OrbitRadius: 2.279e11, AngleAtEpoch: 0.8, AtmosphereHeight: 100_000},
		},
	}
}

func (sh *shell) dispatch(cmd string, args []string) (quit bool) {
	switch strings.ToLower(cmd) {
	case "help":
		sh.help()
	case "exit", "quit":
		return true
	case "bodies":
		sh.bodies()
	case "body":
		sh.body(args)
	case "orbit":
		sh.orbitCmd(args)
	case "transfer":
		sh.transfer(args)
	case "window":
		sh.window(args)
	case "capture":
		sh.captureCmd(args)
	default:
		fmt.Printf("  unknown command %q (try 'help')\n", cmd)
	}
	return false
}

func (sh *shell) help() {
	fmt.Println(`  bodies                          list bodies in the world
  body <name>                     details for one body
  orbit <body> <alt_km>           circular orbit at that altitude
  transfer <from> <to>            ejection + capture Δv and phase angle
  window <from> <to> [y<N> d<N>]  next launch window, after the given date
  capture <body> <vinf_m/s> [alt_km]
                                  capture burn on arrival (default: just above atmosphere)
  exit                            quit`)
}

func (sh *shell) bodies() {
	for _, b := range sh.world.Bodies {
		fmt.Printf("  %-10s μ=%-12.5g parent: %-8s", b.Name, b.Mu, orDash(b.Parent))
		if b.Parent != "" {
			fmt.Printf(" orbit r=%s km", commas(b.OrbitRadius/1000))
		}
		fmt.Println()
	}
}

func (sh *shell) body(args []string) {
	if len(args) != 1 {
		fmt.Println("  usage: body <name>")
		return
	}
	b, err := sh.world.Find(args[0])
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}
	fmt.Printf("  %s\n", b.Name)
	fmt.Printf("  parent       %s\n", orDash(b.Parent))
	fmt.Printf("  μ            %.6g m³/s²\n", b.Mu)
	fmt.Printf("  radius       %s km\n", commas(b.Radius/1000))
	fmt.Printf("  atmosphere   %s km\n", commas(b.AtmosphereHeight/1000))
	if b.Parent != "" {
		p, _ := sh.world.Find(b.Parent)
		fmt.Printf("  orbit r      %s km\n", commas(b.OrbitRadius/1000))
		fmt.Printf("  orbit period %s\n", sh.duration(physics.OrbitPeriod(p.Mu, b.OrbitRadius)))
	}
}

func (sh *shell) orbitCmd(args []string) {
	if len(args) != 2 {
		fmt.Println("  usage: orbit <body> <altitude_km>")
		return
	}
	b, err := sh.world.Find(args[0])
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}
	altKm, err := strconv.ParseFloat(args[1], 64)
	if err != nil || altKm < 0 {
		fmt.Println("  ✗ altitude must be a non-negative number of km")
		return
	}
	alt := altKm * 1000
	if alt < b.AtmosphereHeight {
		fmt.Printf("  ⚠ inside %s's atmosphere (top at %s km)\n", b.Name, commas(b.AtmosphereHeight/1000))
	}
	r := b.Radius + alt

	fmt.Printf("  Circular orbit %s km above %s\n", commas(altKm), b.Name)
	fmt.Printf("  speed    %s m/s\n", commas1(physics.CircularSpeed(b.Mu, r)))
	fmt.Printf("  period   %s\n", sh.duration(physics.OrbitPeriod(b.Mu, r)))
}

// transferPair looks up two bodies that orbit the same parent.
func (sh *shell) transferPair(fromName, toName string) (from, to, parent *physics.Body, ok bool) {
	from, err := sh.world.Find(fromName)
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}
	to, err = sh.world.Find(toName)
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}
	switch {
	case from == to:
		fmt.Println("  ✗ origin and target are the same body")
		return
	case from.Parent == "" || to.Parent == "":
		fmt.Println("  ✗ the root star has no orbit to transfer from or to")
		return
	case !strings.EqualFold(from.Parent, to.Parent):
		fmt.Printf("  ✗ %s orbits %s but %s orbits %s; v1 only handles bodies with the same parent\n",
			from.Name, from.Parent, to.Name, to.Parent)
		return
	}
	parent, _ = sh.world.Find(from.Parent)
	return from, to, parent, true
}

func (sh *shell) transfer(args []string) {
	if len(args) != 2 {
		fmt.Println("  usage: transfer <from> <to>")
		return
	}
	from, to, parent, ok := sh.transferPair(args[0], args[1])
	if !ok {
		return
	}
	h := physics.HohmannTransfer(parent.Mu, from.OrbitRadius, to.OrbitRadius)
	phi := physics.PhaseAngle(from.OrbitRadius, to.OrbitRadius)

	// Hohmann burns are speeds relative to each planet, not burns you do (v1).
	vInfLeave := math.Abs(h["del_v1"])
	vInfArrive := math.Abs(h["del_v2"])

	// The real burn: from low orbit around `from`, so use from's μ, not the parent's.
	eject := physics.CalculateTransferdelv(from.Mu, vInfLeave, from.AtmosphereHeight, from.Radius)
	parkKm := (from.AtmosphereHeight + 10_000) / 1000

	// Capture into a circular orbit just above to's atmosphere (same rule as the parking orbit).
	// Uses to's μ: inside the target's SOI, the target is the body that matters.
	captureR := to.Radius + to.AtmosphereHeight + 10_000
	capture := physics.CaptureDelv(to.Mu, captureR, vInfArrive)
	captureKm := (to.AtmosphereHeight + 10_000) / 1000

	fmt.Printf("  Transfer  %s → %s  (around %s)\n", from.Name, to.Name, parent.Name)
	fmt.Printf("  ejection burn   %s m/s  (from %s km parking orbit)\n", commas1(eject), commas(parkKm))
	fmt.Printf("  capture burn    %s m/s  (into %s km circular orbit)\n", commas1(capture), commas(captureKm))
	fmt.Printf("  total           %s m/s\n", commas1(eject+capture))
	fmt.Printf("  leave %-9s %s m/s relative\n", from.Name, commas1(vInfLeave))
	fmt.Printf("  arrive %-8s %s m/s relative\n", to.Name, commas1(vInfArrive))
	fmt.Printf("  travel time     %s\n", sh.duration(h["time"]))
	fmt.Printf("  phase angle     %.1f°  (%s must be %s %s at launch)\n",
		degrees(phi), to.Name, aheadBehind(phi), from.Name)
}

func (sh *shell) window(args []string) {
	if len(args) < 2 {
		fmt.Println("  usage: window <from> <to> [y<year> d<day>]")
		return
	}
	from, to, parent, ok := sh.transferPair(args[0], args[1])
	if !ok {
		return
	}
	now, err := sh.parseDate(args[2:])
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}

	n1 := 2 * math.Pi / physics.OrbitPeriod(parent.Mu, from.OrbitRadius)
	n2 := 2 * math.Pi / physics.OrbitPeriod(parent.Mu, to.OrbitRadius)
	phi := physics.PhaseAngle(from.OrbitRadius, to.OrbitRadius)
	t := physics.NextWindow(now, from.AngleAtEpoch, to.AngleAtEpoch, n1, n2, phi)

	gapNow := normAngle((to.AngleAtEpoch + n2*now) - (from.AngleAtEpoch + n1*now))
	synodic := 2 * math.Pi / math.Abs(n1-n2)
	h := physics.HohmannTransfer(parent.Mu, from.OrbitRadius, to.OrbitRadius)

	fmt.Printf("  Launch window  %s → %s\n", from.Name, to.Name)
	fmt.Printf("  from         %s\n", sh.date(now))
	fmt.Printf("  next window  %s  (in %s)\n", sh.date(t), sh.duration(t-now))
	fmt.Printf("  arrive       %s\n", sh.date(t+h["time"]))
	fmt.Printf("  phase now    %.1f°   needed %.1f°\n", degrees(gapNow), degrees(phi))
	fmt.Printf("  repeats every %s\n", sh.duration(synodic))
}

// captureCmd works out the capture burn for a ship already arriving at a body,
// given its v∞ relative to that body (e.g. read off mid-mission).
func (sh *shell) captureCmd(args []string) {
	if len(args) < 2 || len(args) > 3 {
		fmt.Println("  usage: capture <body> <vinf_m/s> [alt_km]")
		return
	}
	b, err := sh.world.Find(args[0])
	if err != nil {
		fmt.Println("  ✗", err)
		return
	}
	vinf, err := strconv.ParseFloat(args[1], 64)
	if err != nil || vinf < 0 {
		fmt.Println("  ✗ v∞ must be a non-negative speed in m/s")
		return
	}

	alt := b.AtmosphereHeight + 10_000 // same default as the parking orbit
	if len(args) == 3 {
		altKm, err := strconv.ParseFloat(args[2], 64)
		if err != nil || altKm < 0 {
			fmt.Println("  ✗ altitude must be a non-negative number of km")
			return
		}
		alt = altKm * 1000
		if alt < b.AtmosphereHeight {
			fmt.Printf("  ⚠ inside %s's atmosphere (top at %s km)\n", b.Name, commas(b.AtmosphereHeight/1000))
		}
	}
	r := b.Radius + alt

	fmt.Printf("  Capture at %s  (v∞ %s m/s)\n", b.Name, commas1(vinf))
	fmt.Printf("  periapsis speed %s m/s  (at %s km)\n", commas1(physics.HyperbolicSpeed(b.Mu, r, vinf)), commas(alt/1000))
	fmt.Printf("  orbit speed     %s m/s  (circular)\n", commas1(physics.CircularSpeed(b.Mu, r)))
	fmt.Printf("  capture burn    %s m/s\n", commas1(physics.CaptureDelv(b.Mu, r, vinf)))
}

// ---- time and date ----

func (sh *shell) dayLen() float64 {
	if sh.world.DayLength > 0 {
		return sh.world.DayLength
	}
	return 86400
}

func (sh *shell) yearLen() float64 {
	if sh.world.YearLength > 0 {
		return sh.world.YearLength
	}
	return 365.25 * sh.dayLen()
}

// parseDate reads optional "y<N>" and "d<N>" tokens (1-based: Year 1, Day 1 is the start).
// No tokens means the epoch, Year 1 Day 1.
func (sh *shell) parseDate(tokens []string) (float64, error) {
	year, day := 1.0, 1.0
	for _, tok := range tokens {
		tok = strings.ToLower(tok)
		if len(tok) < 2 || (tok[0] != 'y' && tok[0] != 'd') {
			return 0, fmt.Errorf("bad date part %q (use y<N> and/or d<N>)", tok)
		}
		v, err := strconv.ParseFloat(tok[1:], 64)
		if err != nil || v < 1 {
			return 0, fmt.Errorf("bad date part %q (numbers start at 1)", tok)
		}
		if tok[0] == 'y' {
			year = v
		} else {
			day = v
		}
	}
	return (year-1)*sh.yearLen() + (day-1)*sh.dayLen(), nil
}

// date formats seconds since epoch as "Year 2, Day 130, 03:14".
func (sh *shell) date(sec float64) string {
	year := math.Floor(sec / sh.yearLen())
	rem := sec - year*sh.yearLen()
	day := math.Floor(rem / sh.dayLen())
	rem -= day * sh.dayLen()
	h := int(rem / 3600)
	m := int(math.Mod(rem, 3600) / 60)
	return fmt.Sprintf("Year %d, Day %d, %02d:%02d", int(year)+1, int(day)+1, h, m)
}

// duration formats seconds using the world's day length, e.g. "2d 3h 14m 05s".
func (sh *shell) duration(sec float64) string {
	if sec != sec || sec < 0 { // NaN or negative
		return "—"
	}
	day := sh.dayLen()
	total := int64(sec + 0.5)
	d := total / int64(day)
	rem := total % int64(day)
	h, m, s := rem/3600, rem%3600/60, rem%60
	switch {
	case d > 0:
		return fmt.Sprintf("%dd %dh %02dm %02ds", d, h, m, s)
	case h > 0:
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	default:
		return fmt.Sprintf("%dm %02ds", m, s)
	}
}

// ---- formatting helpers ----

func degrees(rad float64) float64 { return rad * 180 / math.Pi }

// normAngle wraps an angle into (-π, π].
func normAngle(a float64) float64 {
	a = math.Mod(a, 2*math.Pi)
	if a > math.Pi {
		a -= 2 * math.Pi
	} else if a <= -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func aheadBehind(phi float64) string {
	if phi >= 0 {
		return "ahead of"
	}
	return "behind"
}

func signed(v float64) string {
	if v >= 0 {
		return "+" + commas1(v)
	}
	return "-" + commas1(-v)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// commas formats a number with thousands separators and no decimals.
func commas(x float64) string {
	return groupDigits(strconv.FormatFloat(x, 'f', 0, 64))
}

// commas1 formats with one decimal place.
func commas1(x float64) string {
	s := strconv.FormatFloat(x, 'f', 1, 64)
	i := strings.IndexByte(s, '.')
	return groupDigits(s[:i]) + s[i:]
}

func groupDigits(s string) string {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
