package catalogue

import (
	"fmt"
	"regexp"
	"strings"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(title string, year int, tmdbID int64) string {
	base := strings.ToLower(strings.TrimSpace(title))
	base = nonSlugChars.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "movie"
	}
	if year > 0 {
		return fmt.Sprintf("%s-%d", base, year)
	}
	return fmt.Sprintf("%s-%d", base, tmdbID)
}

func genreSlug(name string) string {
	base := strings.ToLower(strings.TrimSpace(name))
	base = nonSlugChars.ReplaceAllString(base, "-")
	return strings.Trim(base, "-")
}
