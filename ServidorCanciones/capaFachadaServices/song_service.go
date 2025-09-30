package capaFachadaServices

import (
	"log"

	// Importamos la capa de datos (repositorio)
	"proyecto.local/servidor-canciones/data"
	// Importamos los DTOs generados por gRPC
	pb "proyecto.local/servidor-canciones/serviciosCancion"
)

// GetGenresService es la función de la fachada para obtener géneros.
// Por ahora, su lógica es simple: llama al repositorio y devuelve los datos.
func GetGenresService() ([]*pb.Genre, error) {
	log.Println("Fachada: Solicitando géneros desde la capa de datos.")

	// En el futuro, aquí podría haber lógica de validación o caching.

	genres := data.GetGenres()

	if len(genres) == 0 {
		log.Println("Fachada: No se encontraron géneros.")
	}

	return genres, nil
}

// GetSongsByGenreService es la función de la fachada para obtener canciones por género.
func GetSongsByGenreService(genreID int32) ([]*pb.Song, error) {
	log.Printf("Fachada: Solicitando canciones para el género ID %d.", genreID)

	// Aquí podríamos añadir lógica de validación.
	// Por ejemplo, verificar que el ID no sea negativo.
	if genreID <= 0 {
		// return nil, errors.New("invalid genre ID")
	}

	songs := data.GetSongsByGenre(genreID)

	return songs, nil
}
