package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"proyecto.local/servidor-canciones/capaControladores"
	pb "proyecto.local/servidor-canciones/serviciosCancion"
)

// Usamos un puerto diferente para este servidor
const port = ":50052"

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Fallo al escuchar: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterSongServiceServer(grpcServer, &capaControladores.SongServerController{})
	log.Printf("Servidor de Canciones gRPC escuchando en %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Fallo al iniciar servidor: %v", err)
	}
}
