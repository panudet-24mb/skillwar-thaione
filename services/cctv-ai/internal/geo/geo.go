// Package geo has the distance helpers used to match cameras, stations and users.
package geo

import (
	"fmt"
	"math"
	"sort"
)

const earthRadiusKM = 6371.0088

// HaversineKM returns the great-circle distance between two points.
func HaversineKM(lat1, lng1, lat2, lng2 float64) float64 {
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp := p2 - p1
	dl := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * earthRadiusKM * math.Asin(math.Min(1, math.Sqrt(a)))
}

// ValidatePoint rejects coordinates outside the valid range.
func ValidatePoint(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return fmt.Errorf("invalid coordinates: %v, %v", lat, lng)
	}
	return nil
}

// Scored is an item with its distance from the query point.
type Scored[T any] struct {
	Item       T
	DistanceKM float64
}

// Nearest returns up to limit items sorted by distance. radiusKM <= 0 means no radius.
func Nearest[T any](items []T, lat, lng float64, pos func(T) (float64, float64), limit int, radiusKM float64) ([]Scored[T], error) {
	if err := ValidatePoint(lat, lng); err != nil {
		return nil, err
	}
	out := make([]Scored[T], 0, len(items))
	for _, it := range items {
		ilat, ilng := pos(it)
		d := HaversineKM(lat, lng, ilat, ilng)
		if radiusKM <= 0 || d <= radiusKM {
			out = append(out, Scored[T]{Item: it, DistanceKM: d})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DistanceKM < out[j].DistanceKM })
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
