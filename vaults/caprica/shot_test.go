package caprica

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults/authoring"
)

// shotScene is a small grounded set under the version 2 schema, lit by
// the sun, with the lines added under scene.
func shotScene(add string) []byte {
	return []byte(`"$schema": https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: shot
  seed: 1
  light: sun
  film: {width: 64, height: 36, rays: 1, exposure: 1}
  cameras:
    only: {title: only, orientation: {look_at: [0, 0, 2]}, location: {at: [0, -5, 2]}}
` + add)
}

// shotPlace is the Tidal Basin, where a shot's scene stands.
const shotPlace = "  location: {lat: 38.8853, lon: -77.0386}\n"

// moment is a when as the scene keys write it, and as a view gives it.
type moment struct{ date, clock, offset string }

// keys is the moment written as scene keys.
func (at moment) keys() string {
	return "  date: \"" + at.date + "\"\n  timeofday: " + at.clock +
		"\n  utc-offset: {value: " + at.offset + ", unit: h}\n"
}

// when is the moment as a view's when.
func (at moment) when(t *testing.T) authoring.When {
	t.Helper()
	clock, err := strconv.Atoi(at.clock)
	if err != nil {
		t.Fatal(err)
	}
	offset, err := strconv.ParseFloat(at.offset, 64)
	if err != nil {
		t.Fatal(err)
	}
	return authoring.When{Date: at.date, TimeOfDay: &clock,
		Offset: &authoring.Quantity{Value: &offset, Unit: "h"}}
}

// sunOf is where the set the source says puts its worked sun.
func sunOf(t *testing.T, source []byte) (azimuth, altitude float64) {
	t.Helper()
	made, err := set.Read("shot.yaml", source)
	if err != nil {
		t.Fatal(err)
	}
	sun, said := made.Sunlit()
	if !said {
		t.Fatal("the set has no sun")
	}
	return sun.Where()
}

// A view's when puts the sun where the same keys written in the scene
// put it, to the bit, over a scene that says no moment and over one that
// says another; and two moments put it in two places.
func TestAShotWorksTheSunAsTheSceneKeysWould(t *testing.T) {
	earlier := moment{"2001-01-01", "100", "3"}
	var altitudes []float64
	for _, at := range []moment{{"2026-03-20", "830", "-4"},
		{"2026-06-21", "1200", "0"}, {"2026-12-21", "1655", "5.5"}} {
		wantAzimuth, wantAltitude := sunOf(t, shotScene(shotPlace+at.keys()))
		for _, base := range []string{shotPlace, shotPlace + earlier.keys()} {
			drawn, err := shot(shotScene(base), at.when(t))
			if err != nil {
				t.Fatal(err)
			}
			azimuth, altitude := sunOf(t, drawn)
			if math.Float64bits(azimuth) != math.Float64bits(wantAzimuth) ||
				math.Float64bits(altitude) != math.Float64bits(wantAltitude) {
				t.Errorf("%v over %q: sun at %v, %v; the keys put it at %v, %v",
					at, base, azimuth, altitude, wantAzimuth, wantAltitude)
			}
		}
		altitudes = append(altitudes, wantAltitude)
	}
	if altitudes[0] == altitudes[1] || altitudes[1] == altitudes[2] {
		t.Fatalf("three moments gave the sun altitudes %v", altitudes)
	}
}

// the anti-test: a when over a scene with no location, or one that says
// its sun's azimuth and altitude, is refused; a clock time the scene key
// refuses is refused by the set reader in the same words, its place aside.
// anti-test of TestAShotWorksTheSunAsTheSceneKeysWould
func TestAShotRefusesWhatTheSceneKeysWouldNot(t *testing.T) {
	at := moment{"2026-03-20", "830", "-4"}
	for name, source := range map[string][]byte{
		"no location": shotScene(""),
		"typed sun":   shotScene(shotPlace + "  sun: {azimuth: 180, altitude: 40}\n"),
		"two documents": append(shotScene(shotPlace),
			[]byte("---\nscene: {name: second}\n")...),
	} {
		if _, err := shot(source, at.when(t)); err == nil {
			t.Errorf("%s: wrote a when over the scene", name)
		}
	}
	late := moment{"2026-03-20", "2500", "-4"}
	_, written := set.Read("shot.yaml", shotScene(shotPlace+late.keys()))
	drawn, err := shot(shotScene(shotPlace), late.when(t))
	if err != nil {
		t.Fatal(err)
	}
	_, shotErr := set.Read("shot.yaml", drawn)
	if written == nil || shotErr == nil ||
		unplaced(written) != unplaced(shotErr) ||
		!strings.Contains(shotErr.Error(), "timeofday") {
		t.Fatalf("the scene key gave %v and the shot gave %v", written, shotErr)
	}
}

// unplaced is a set reader's refusal without its file, line and column,
// which differ between a file and the same file with a when written in.
func unplaced(err error) string {
	_, words, _ := strings.Cut(err.Error(), ": ")
	return words
}

// shotDocument is a bundle's yaz.yaml whose document scene is a space
// file and whose views look at the grounded scene.yaml, with the views
// given added.
func shotDocument(views string) string {
	return "version: 1\nworld: shots\nscene: space.yaml\ncameras:\n" +
		"  plain: {name: only, scene: scene.yaml}\n" + views
}

// shotView is a view of scene.yaml at the moment given.
func shotView(name, scene, date, clock, value, unit string) string {
	return "  " + name + ": {name: only, scene: " + scene + ", when: {date: \"" +
		date + "\", timeofday: " + clock + ", utc-offset: {value: " + value +
		", unit: " + unit + "}}}\n"
}

// shotBundle is the document packed with the grounded scene, a scene with
// no location and the space file, and decoded as a draw decodes it.
func shotBundle(t *testing.T, document string) (authoring.Document, error) {
	t.Helper()
	source := fstest.MapFS{authoring.DocumentName: {Data: []byte(document)},
		"scene.yaml": {Data: shotScene(shotPlace)},
		"bare.yaml":  {Data: shotScene("")},
		"space.yaml": {Data: shotScene("  setting: space\n")}}
	doc, _, err := authoring.Gather(source)
	if err != nil {
		return authoring.Document{}, err
	}
	var archive bytes.Buffer
	if err := authoring.EncodeYAZ(&archive, doc, source); err != nil {
		t.Fatal(err)
	}
	return authoring.DecodeYAZ(bytes.NewReader(archive.Bytes()),
		int64(archive.Len()))
}

// Every when in a bundle is held to its scene: good moments pass, and a
// date, a clock time or an offset the scene keys refuse, or a scene with
// no location, is refused by name wherever the bundle is read: by
// CheckShots, by a draw of another view and by the catalogue. A when on a
// view with no scene, the space route, is refused at packing and decoding.
func TestEveryWhenIsHeldToItsScene(t *testing.T) {
	good := shotView("spring", "scene.yaml", "2026-03-20", "1200", "-4", "h") +
		shotView("autumn", "scene.yaml", "2026-09-22", "1200", "-4", "h")
	doc, err := shotBundle(t, shotDocument(good))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckShots(doc); err != nil {
		t.Fatal(err)
	}
	for name, view := range map[string]string{
		"banana date": shotView("bad", "scene.yaml", "banana", "1200", "-4", "h"),
		"clock 2500":  shotView("bad", "scene.yaml", "2026-03-20", "2500", "-4", "h"),
		"offset 99 x": shotView("bad", "scene.yaml", "2026-03-20", "1200", "99", "x"),
		"no location": shotView("bad", "bare.yaml", "2026-03-20", "1200", "-4", "h"),
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := shotBundle(t, shotDocument(good+view))
			if err != nil {
				t.Fatalf("the bundle did not pack: %v", err)
			}
			_, _, _, drawErr := RenderSource(doc, "plain")
			for _, err := range []error{CheckShots(doc), drawErr} {
				if err == nil || !strings.Contains(err.Error(), `view "bad"`) {
					t.Fatalf("a bad when was not refused by name: %v", err)
				}
			}
		})
	}
	space := "  bad: {name: only, when: {date: \"2026-03-20\", timeofday: " +
		"1200, utc-offset: {value: -4, unit: h}}}\n"
	if _, err := shotBundle(t, shotDocument(good+space)); err == nil {
		t.Fatal("a when on the space route packed")
	}
}

// Drawing a view writes its when over the scene it names: two shots of
// one scene file are two sources, each saying its own date, and a view
// with no when reads the scene as the file says it.
func TestRenderSourceDrawsEachShotAtItsMoment(t *testing.T) {
	doc, err := shotBundle(t, shotDocument(
		shotView("spring", "scene.yaml", "2026-03-20", "1200", "-4", "h")+
			shotView("autumn", "scene.yaml", "2026-09-22", "1200", "-4", "h")))
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string][]byte{}
	for _, view := range []string{"spring", "autumn", "plain"} {
		camera := doc.Cameras[view]
		_, data, err := readBundledScene(doc, camera.Scene, true, camera.When)
		if err != nil {
			t.Fatalf("%s: %v", view, err)
		}
		sources[view] = data
	}
	if !bytes.Contains(sources["spring"], []byte("2026-03-20")) ||
		!bytes.Contains(sources["autumn"], []byte("2026-09-22")) ||
		bytes.Contains(sources["plain"], []byte("date:")) {
		t.Fatalf("the shots did not carry their dates:\n%s\n%s\n%s",
			sources["spring"], sources["autumn"], sources["plain"])
	}
	if bytes.Equal(sources["spring"], sources["autumn"]) {
		t.Fatal("two shots drew one source")
	}
}
