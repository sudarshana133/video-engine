package constants

import "fmt"

type CacheKeys string

const (
	GenresCacheKey CacheKeys = "genres"
	VideosCacheKey CacheKeys = "videos"
)

func VideoKey(id string) string {
	return fmt.Sprintf("video:%s", id)
}

const (
	SeriesCacheKey CacheKeys = "series"
)

func SeriesKey(id string) string {
	return fmt.Sprintf("series:%s", id)
}

func SeasonKey(id string) string {
	return fmt.Sprintf("seasons:%s", id)
}
