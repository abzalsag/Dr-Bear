package handler

import (
	"context"
	"time"

	"golang.org/x/net/websocket"
)

func (a *Handler) events(ws *websocket.Conn) {
	defer ws.Close()
	id := owner(ws.Request())
	if id == "" || a.updates == nil {
		return
	}
	ctx, cancel := context.WithCancel(ws.Request().Context())
	defer cancel()
	updates, err := a.updates.SubscribeVisits(ctx, id)
	if err != nil {
		return
	}
	ws.MaxPayloadBytes = 512
	go func() {
		defer cancel()
		for {
			var message string
			if websocket.Message.Receive(ws, &message) != nil {
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			_ = ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if websocket.Message.Send(ws, update) != nil {
				return
			}
		}
	}
}
