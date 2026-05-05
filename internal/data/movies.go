package data

import "time"

type Movie struct {
	ID        int       `json:"id"`               // Unique integer ID for the Movie
	CreatedAt time.Time `json:"-"`                // Timestamp for when the movie is added to our db, it has implemented the '-' hide directive, so it's not showed to the final user
	Title     string    `json:"title"`            // Movie title
	Year      int       `json:"year,omitzero"`    // Movie release date, implements the omitzero directive, it hides the data once it's setted in his zero data type value
	Runtime   int       `json:"runtime,omitzero"` // Movie runtime (minutes)
	Genres    []string  `json:"genres,omitzero"`  // Slice of genres for the movie
	Version   int       `json:"version"`          // The version number start at 1 and will be incremented each time the movie information is updated
}

// Every field that it's required to be processed by json.Marshal must be Exposed with the capital letter
