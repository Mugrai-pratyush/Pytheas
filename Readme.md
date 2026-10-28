# Pytheas

**Interplanetary Trajectory Planner**

Pytheas is a command-line tool for preliminary interplanetary mission planning. You describe a star system (planets, moons, their masses and orbits) in a JSON file, and Pytheas tells you how to get between them:

- **Ejection Δv:** the burn needed to leave a low parking orbit for the target
- **Hohmann transfer:** departure and arrival speeds relative to each planet, and travel time
- **Phase angle:** where the target must be relative to the origin at launch
- **Launch windows:** the next window after any date, and how often windows repeat

It works for any system: the real Solar System, a fictional one, or a game world.

> Named after Pytheas of Massalia, a Greek explorer who used astronomy to navigate.

## Running it

Requires [Go](https://go.dev/dl/) 1.22 or newer. No other dependencies.

```sh
git clone https://github.com/Mugrai-pratyush/Pytheas.git
cd pytheas
go build -o pytheas .
./pytheas
```

On the first run, Pytheas writes `world.template.json`, an example system with the Sun, Earth and Mars. Copy it to `world.json`, edit it to describe your system, and run again.

## Commands

```
bodies                          list bodies in the world
body <name>                     details for one body
orbit <body> <alt_km>           circular orbit at that altitude
transfer <from> <to>            Δv and phase angle for a transfer
window <from> <to> [y<N> d<N>]  next launch window, after the given date
exit                            quit
```

Example, using the included Sun/Earth/Mars world:

```
Pytheas> transfer Earth Mars
  Transfer  Earth → Mars  (around Sun)
  ejection burn   3,632.4 m/s  (from 110 km parking orbit)
  leave Earth     2,943.5 m/s relative
  arrive Mars     2,647.9 m/s relative  (capture not included)
  travel time     258d 19h 51m 53s
  phase angle     44.3°  (Mars must be ahead of Earth at launch)
```

## World file

All values are SI units (metres, seconds, radians, m³/s²).

```json
{
  "name": "Inner Solar System",
  "day_length": 86400,
  "year_length": 31557600,
  "bodies": [
    { "name": "Sun",   "parent": "",    "mu": 1.32712440018e20, "radius": 6.957e8 },
    { "name": "Earth", "parent": "Sun", "mu": 3.986004418e14,   "radius": 6.371e6,
      "orbit_radius": 1.496e11, "angle_at_epoch": 0, "atmosphere_height": 100000 }
  ]
}
```

Exactly one body (the star) has no parent. The parking orbit is set 10 km above `atmosphere_height`, or 10 km above the surface for airless bodies.

## Assumptions

Pytheas gives first-pass estimates, not flight-ready trajectories:

- Orbits are circular and in the same plane.
- Patched-conic approximation: only one body's gravity acts at a time.
- Burns are instantaneous.

## Future plans

- **Capture Δv:** the burn needed to enter orbit at the destination
- **Ascent Δv:** the cost of reaching a given orbital altitude from the surface