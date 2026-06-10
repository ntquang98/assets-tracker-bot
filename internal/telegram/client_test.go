package telegram

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendMessageReturnsChatMigratedError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ok": false,
			"description": "Bad Request: group chat was upgraded to a supergroup chat",
			"parameters": {"migrate_to_chat_id": -1001234567890}
		}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient("test-token", server.Client())
	client.baseURL = server.URL

	err := client.SendMessage(context.Background(), -12345, "hello")
	var migrated *ChatMigratedError
	if !errors.As(err, &migrated) {
		t.Fatalf("err = %v, want ChatMigratedError", err)
	}
	if migrated.NewChatID != -1001234567890 {
		t.Fatalf("new chat id = %d", migrated.NewChatID)
	}
}
