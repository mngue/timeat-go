package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ringsaturn/tzf"
)

type geocodeResponse struct {
	Features []geocodeFeature `json:"features"`
}

type geocodeFeature struct {
	Properties geocodeProperties `json:"properties"`
	Geometry   geocodeGeometry   `json:"geometry"`
}

type geocodeProperties struct {
	DisplayName string `json:"display_name"`
}

type geocodeGeometry struct {
	Coordinates []float64 `json:"coordinates"` // [lng, lat]
}

func geocode(location string) (lat, lng float64, address string, err error) {
	base, err := url.Parse("https://nominatim.openstreetmap.org/search")
	if err != nil {
		return
	}
	params := url.Values{}
	params.Add("q", location)
	params.Add("format", "geojson")
	base.RawQuery = params.Encode()
	client := http.Client{}
	req, err := http.NewRequest("GET", base.String(), nil)
	if err != nil {
		return
	}
	req.Header = http.Header{
		"User-Agent": {"timeat"},
	}
	res, err := client.Do(req)
	if err != nil {
		return
	}
	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return
	}
	err = res.Body.Close()
	if err != nil {
		return
	}
	var parsedResponse geocodeResponse

	err = json.Unmarshal(bytes, &parsedResponse)
	if err != nil {
		return
	}

	if len(parsedResponse.Features) == 0 {
		return 0, 0, "", fmt.Errorf("no results found for %q", location)
	}

	feature := parsedResponse.Features[0]
	lng = feature.Geometry.Coordinates[0]
	lat = feature.Geometry.Coordinates[1]
	return lat, lng, feature.Properties.DisplayName, nil
}

func getTimezoneByLatLng(lat, lng float64) (tz string, err error) {
	finder, err := tzf.NewDefaultFinder()
	if err != nil {
		return
	}
	return finder.GetTimezoneName(lng, lat), nil
}

func resolveTimezone(location string) (tz string, city string, err error) {
	if strings.EqualFold(location, "utc") {
		return "UTC", "UTC", nil
	}

	key := strings.ToLower(strings.TrimSpace(location))
	cache := loadCache()

	if found, ok := cache[key]; ok {
		return found.Timezone, found.City, nil
	}

	lat, lng, address, err := geocode(location)
	if err != nil {
		return
	}
	tz, err = getTimezoneByLatLng(lat, lng)
	if err != nil {
		return
	}

	cache[key] = cacheEntry{Timezone: tz, City: address}
	saveCache(cache)
	return tz, address, nil
}
