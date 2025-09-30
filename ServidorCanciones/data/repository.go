package data

import (
	pb "proyecto.local/servidor-canciones/serviciosCancion"
)

// genres es una lista de género
var genres = []*pb.Genre{
	{Id: 1, Name: "Regueton"},
	{Id: 2, Name: "Techno"},
	{Id: 3, Name: "Rock"},
}

// songs es una lista de canciones con géneros asociados, estas deben estar tambien en el servidor de streaming
var songs = []*pb.Song{
	{Id: 101, Title: "Gasolina", Artist: "Daddy Yankee", Filename: "gasolina.mp3", Album: "Barrio fino", ReleaseYear: 2004, Duration: "3:13", GenreId: 1},
	{Id: 102, Title: "Dákiti", Artist: "Bad Bunny & Jhay Cortez", Filename: "dakiti.mp3", Album: "El último tour del mundo", ReleaseYear: 2020, Duration: "3:25", GenreId: 1},
	{Id: 104, Title: "Red Armor", Artist: "Niki Istrefi", Filename: "red_armor.mp3", Album: "Euromantic001", ReleaseYear: 2017, Duration: "4:40", GenreId: 2},
	{Id: 104, Title: "Fantastic Life", Artist: "Cult Member", Filename: "fantastic_life.mp3", Album: "Stockholm", ReleaseYear: 2018, Duration: "4:51", GenreId: 2},
	{Id: 105, Title: "De Música Ligera", Artist: "Soda Stereo", Filename: "musica_ligera.mp3", Album: "Canción animal", ReleaseYear: 1990, Duration: "3:33", GenreId: 3},
	{Id: 106, Title: "Entre Dos Tierras", Artist: "Héroes del Silencio", Filename: "dos_tierras.mp3", Album: "Senderos de traición", ReleaseYear: 1990, Duration: "6:08", GenreId: 3},
	{Id: 107, Title: "Lamento Boliviano", Artist: "Enanitos Verdes", Filename: "lamento_boliviano.mp3", Album: "Big bang", ReleaseYear: 1994, Duration: "3:42", GenreId: 3},
}

// GetGenres devuelve la lista de géneros disponibles
func GetGenres() []*pb.Genre {
	return genres
}

// GetSongsByGenre devuelve la lista de canciones para un género específico
func GetSongsByGenre(genreID int32) []*pb.Song {
	var result []*pb.Song
	for _, song := range songs {
		if song.GenreId == genreID {
			result = append(result, song)
		}
	}
	return result
}
