package providers

import (
	"context"
	"time"
)

// ImportedMovie is the normalized catalogue record shared by all connectors.
type ImportedMovie struct {
	Provider           string
	ProviderContentID  string
	Title              string
	OriginalTitle      string
	Description        string
	ReleaseYear        int
	DurationSeconds    int
	PosterURL          string
	BackdropURL        string
	TMDBID             *int64
	IMDbID             *string
	PlaybackMode       string
	EmbedURL           *string
	ExternalURL        *string
	EmbeddingAllowed   bool
	SyncSupported      bool
	AvailableCountries []string
	RightsValidFrom    *time.Time
	RightsValidUntil   *time.Time
	Popularity         float64
	VoteAverage        float64
	VoteCount          int
	OriginalLanguage   string
	GenreTMDBIDs       []int
	GenreNames         []string
}

type SourceVerification struct {
	ProviderContentID string
	Embeddable        bool
	Public            bool
	Status            string
	CheckedAt         time.Time
	FailureReason     string
}

// ProviderConnector is the shared ingestion interface for catalogue providers.
type ProviderConnector interface {
	Name() string

	FetchChanges(
		ctx context.Context,
		cursor string,
	) ([]ImportedMovie, string, error)

	FetchMovie(
		ctx context.Context,
		providerContentID string,
	) (*ImportedMovie, error)

	VerifySource(
		ctx context.Context,
		providerContentID string,
	) (*SourceVerification, error)

	CheckAvailability(
		ctx context.Context,
		providerContentID string,
		countryCode string,
	) (bool, error)
}
