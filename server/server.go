package server

import (
	gen "arboreum/api/proto"
	"arboreum/internal/service"
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
)

type TwinServer struct {
	gen.UnimplementedTwinServiceServer
	service *service.TwinService
}

func NewTwinServer(service *service.TwinService) *TwinServer {
	return &TwinServer{
		service: service,
	}
}

func (s *TwinServer) ProcessPrompt(ctx context.Context, req *gen.PromptRequest) (*gen.PromptResponse, error) {
	response, err := s.service.ProcessPrompt(req.Prompt)
	if err != nil {
		return nil, err
	}

	return &gen.PromptResponse{
		Response:   response,
		ModelUsed:  "Twin Service (Ollama + Gemini)",
		StatusCode: 200,
	}, nil
}

func StartServer(ctx context.Context, port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	// Inicialize seu serviço
	twinService := service.NewTwinService(ctx)
	twinServer := NewTwinServer(twinService)

	// Crie o servidor gRPC
	grpcServer := grpc.NewServer()
	gen.RegisterTwinServiceServer(grpcServer, twinServer)

	log.Printf("Servidor gRPC iniciado na porta %s", port)
	return grpcServer.Serve(lis)
}
