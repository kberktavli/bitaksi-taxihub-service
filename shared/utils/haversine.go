package utils

import "math"

const earthRadiusKm = 6371.0

// Haversine - iki nokta arasındaki mesafeyi hesaplıyor (Haversine formülü kullanarak)
// Sonucu kilometre cinsinden dönüyor
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	// Dereceleri radyana çeviriyoruz
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	// Haversine formülü
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}
