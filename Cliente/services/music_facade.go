/*
Package services implementa la fachada de servicios para el cliente de música.

La fachada encapsula toda la complejidad de comunicación con los servidores gRPC,
proporcionando una interfaz limpia y simple para las capas superiores.
*/
package services

import (
	"context"
	"io"

	"proyecto.local/cliente/cancionConsumer"
	"proyecto.local/cliente/models"
	"proyecto.local/cliente/streamingConsumer"
	pbSongs "proyecto.local/servidor-canciones/serviciosCancion"
	pbStreaming "proyecto.local/servidor-streaming/serviciosCancion"
)

// MusicFacade encapsula todos los servicios de música
type MusicFacade struct {
	cancionConsumer   *cancionConsumer.CancionConsumer
	streamingConsumer *streamingConsumer.StreamingConsumer
	streamingClient   pbStreaming.StreamingServiceClient
}

// NewMusicFacade crea una nueva instancia de la fachada
func NewMusicFacade(songsClient pbSongs.SongServiceClient, streamingClient pbStreaming.StreamingServiceClient) *MusicFacade {
	return &MusicFacade{
		cancionConsumer:   cancionConsumer.NewCancionConsumer(songsClient),
		streamingConsumer: streamingConsumer.NewStreamingConsumer(),
		streamingClient:   streamingClient,
	}
}

// GetGenres obtiene todos los géneros disponibles
func (f *MusicFacade) GetGenres() ([]models.Genre, error) {
	return f.cancionConsumer.GetGenres()
}

// GetSongsByGenre obtiene todas las canciones de un género específico
func (f *MusicFacade) GetSongsByGenre(genreID int32) ([]models.Song, error) {
	return f.cancionConsumer.GetSongsByGenre(genreID)
}

// PlaySong inicia la reproducción de una canción mediante streaming
func (f *MusicFacade) PlaySong(filename string, stopSignal chan bool) error {
	req := &pbStreaming.StreamSongRequest{SongTitle: filename}
	stream, err := f.streamingClient.StreamSong(context.Background(), req)
	if err != nil {
		return err
	}

	// Crear pipes para el streaming
	reader, writer := io.Pipe()
	done := make(chan struct{})

	// Iniciar las gorrutinas para manejar el streaming
	go f.streamingConsumer.RecibirCancion(stream, writer)
	go f.streamingConsumer.DecodificarReproducir(reader, done, stopSignal)

	// Esperar a que termine la reproducción
	<-done
	return nil
}
