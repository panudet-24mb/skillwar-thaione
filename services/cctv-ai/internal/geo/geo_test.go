package geo

import (
	"math"
	"testing"
)

type pt struct {
	name     string
	lat, lng float64
}

func pos(p pt) (float64, float64) { return p.lat, p.lng }

func TestHaversineKnownDistance(t *testing.T) {
	// Victory Monument to Silom-Naradhiwas, about 4.4 km.
	d := HaversineKM(13.7649, 100.5383, 13.7262, 100.52797)
	if math.Abs(d-4.45) > 0.2 {
		t.Fatalf("distance = %.3f km, want about 4.45", d)
	}
	if HaversineKM(13.7, 100.5, 13.7, 100.5) != 0 {
		t.Fatal("same point must be 0 km")
	}
}

func TestNearestSortsLimitsAndFilters(t *testing.T) {
	items := []pt{{"far", 13.9, 100.6}, {"near", 13.7263, 100.528}, {"mid", 13.75, 100.53}}
	got, err := Nearest(items, 13.7262, 100.52797, pos, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Item.name != "near" || got[1].Item.name != "mid" {
		t.Fatalf("got %+v", got)
	}
	got, _ = Nearest(items, 13.7262, 100.52797, pos, 10, 1)
	if len(got) != 1 || got[0].Item.name != "near" {
		t.Fatalf("radius 1 km: got %+v", got)
	}
}

func TestNearestRejectsInvalidPoint(t *testing.T) {
	for _, p := range [][2]float64{{91, 0}, {0, 181}, {math.NaN(), 0}} {
		if _, err := Nearest([]pt{}, p[0], p[1], pos, 1, 0); err == nil {
			t.Errorf("%v: want error", p)
		}
	}
}
