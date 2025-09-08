package main

import (
	"arboreum/server"
	"context"
	"log"
)

func main() {

	ctx := context.Background()

	err := server.StartServer(ctx, "50051")
	if err != nil {
		log.Fatalf("Erro ao subir servidor %s", err)
	}
}
