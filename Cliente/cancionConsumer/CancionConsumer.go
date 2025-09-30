package cancionConsumer

import (
	"context"

	"proyecto.local/cliente/models"
	pbSongs "proyecto.local/servidor-canciones/serviciosCancion"
)

// CancionConsumer se encarga de la lógica de obtención de canciones y géneros.
type CancionConsumer struct {
	songsClient pbSongs.SongServiceClient
}

// NewCancionConsumer crea una nueva instancia de CancionConsumer.
func NewCancionConsumer(songsClient pbSongs.SongServiceClient) *CancionConsumer {
	return &CancionConsumer{songsClient: songsClient}
}

// GetGenres obtiene todos los géneros disponibles.
func (cc *CancionConsumer) GetGenres() ([]models.Genre, error) {
	res, err := cc.songsClient.GetGenres(context.Background(), &pbSongs.GetGenresRequest{})
	if err != nil {
		return nil, err
	}

	// Convertir de protobuf a modelos de dominio
	genres := make([]models.Genre, len(res.Genres))
	for i, g := range res.Genres {
		genres[i] = models.Genre{
			ID:   g.Id,
			Name: g.Name,
		}
	}
	return genres, nil
}

// GetSongsByGenre obtiene todas las canciones de un género específico.
func (cc *CancionConsumer) GetSongsByGenre(genreID int32) ([]models.Song, error) {
	req := &pbSongs.GetSongsByGenreRequest{GenreId: genreID}
	res, err := cc.songsClient.GetSongsByGenre(context.Background(), req)
	if err != nil {
		return nil, err
	}

	// Convertir de protobuf a modelos de dominio
	songs := make([]models.Song, len(res.Songs))
	for i, s := range res.Songs {
		songs[i] = models.Song{
			ID:          s.Id,
			Title:       s.Title,
			Artist:      s.Artist,
			Album:       s.Album,
			ReleaseYear: s.ReleaseYear,
			Duration:    s.Duration,
			Filename:    s.Filename,
		}
	}
	return songs, nil
}
