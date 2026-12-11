# scene/daylight

rg search terms: sun position, sun direction, solar position, Sun,
SunPosition, latitude longitude time, sunlight direction, azimuth altitude

**What it is.** Computes the geometric direction of sunlight at a place and
instant (`Sun(latitude, longitude, at)`), independently of any scene's
lighting or atmosphere.

**Where it sits.** Used by `scene/named` and `set`. It imports no slayer
package. Not to be confused with `scrith/scene/sky`, which is the light arriving
by direction.

**Start reading at.** `sun.go`.
