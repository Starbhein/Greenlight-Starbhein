package data

import "time"

type Movie struct {
	ID        int       // Unique integer ID for the Movie
	CreatedAt time.Time // Timestamp for when the movie is added to our db
	Title     string    // Movie title
	Year      int       // Movie release date
	Runtime   int       // Movie runtime (minutes)
	Genres    []string  // Slice of genres for the movie
	Version   int       // The version number start at 1 and will be incremented each time the movie information is updated
}

// Every field that it's required to be processed by json.Marshal must be Exposed with the capital letter
