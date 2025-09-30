/*
Package capaControladores implementa los controladores gRPC para el servidor de canciones.

Este paquete define el struct SongServerController que implementa los métodos del servicio gRPC
definidos en el archivo songs.proto, permitiendo manejar las solicitudes de los clientes para
obtener géneros y canciones.
*/
package capaControladores

import (
	"context"

	"proyecto.local/servidor-canciones/capaFachadaServices"
	pb "proyecto.local/servidor-canciones/serviciosCancion"
)

// SongServerController es un struct tratado como un objeto que implementa el servicio gRPC definido en songs.proto
type SongServerController struct {
	pb.UnimplementedSongServiceServer
}

// GetGenres devuelve la lista de géneros disponibles
func (s *SongServerController) GetGenres(ctx context.Context, req *pb.GetGenresRequest) (*pb.GetGenresResponse, error) {
	genres, err := capaFachadaServices.GetGenresService()
	if err != nil {
		return nil, err // Devolvemos el error al cliente
	}

	return &pb.GetGenresResponse{Genres: genres}, nil
}

// GetSongsByGenre devuelve la lista de canciones para un género específico
func (s *SongServerController) GetSongsByGenre(ctx context.Context, req *pb.GetSongsByGenreRequest) (*pb.GetSongsByGenreResponse, error) {
	genreID := req.GetGenreId()

	// Llamamos a la función de la fachada
	songs, err := capaFachadaServices.GetSongsByGenreService(genreID)
	if err != nil {
		return nil, err
	}

	return &pb.GetSongsByGenreResponse{Songs: songs}, nil
}
