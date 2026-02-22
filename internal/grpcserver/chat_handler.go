package grpcserver

import (
	"context"

	"github.com/IvanOplesnin/GRPCGOLANG.git/gen/chatv1"
)



type ChatService interface {
}

type ChatServer struct {
	chatv1.UnimplementedChatServiceServer
	svc ChatService
}

func (c *ChatServer) CreateRoom(context.Context, *chatv1.CreateRoomRequest) (*chatv1.Room, error) {
	return nil, nil
}
