/*
Package models define las estructuras de dominio del cliente, independientes de protobuf.

Estas estructuras representan los datos de negocio de manera limpia,
sin acoplar el código de presentación a los detalles de implementación de gRPC.
*/
package models

// Genre representa un género musical en el dominio del cliente
type Genre struct {
	ID   int32
	Name string
}

// Song representa una canción en el dominio del cliente
type Song struct {
	ID          int32
	Title       string
	Artist      string
	Album       string
	ReleaseYear int32
	Duration    string
	Filename    string
}
