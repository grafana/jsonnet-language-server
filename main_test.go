package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jdbaldry/go-language-server-protocol/jsonrpc2"
	"github.com/jdbaldry/go-language-server-protocol/lsp/protocol"
)

func TestInitializeOmitsSignatureHelpCapability(t *testing.T) {
	original := &protocol.InitializeResult{
		Capabilities: protocol.ServerCapabilities{
			HoverProvider: true,
			CompletionProvider: protocol.CompletionOptions{
				TriggerCharacters: []string{"."},
			},
		},
	}
	original.ServerInfo.Name = "jsonnet-language-server"
	original.ServerInfo.Version = "dev"

	handler := hideSignatureHelpCapability(func(ctx context.Context, reply jsonrpc2.Replier, _ jsonrpc2.Request) error {
		return reply(ctx, original, nil)
	})
	req, err := jsonrpc2.NewCall(jsonrpc2.NewIntID(1), "initialize", &protocol.ParamInitialize{})
	if err != nil {
		t.Fatal(err)
	}
	var result interface{}
	if err := handler(context.Background(), func(_ context.Context, resp interface{}, err error) error {
		if err != nil {
			return err
		}
		result = resp
		return nil
	}, req); err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Capabilities map[string]json.RawMessage `json:"capabilities"`
		ServerInfo   struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded.Capabilities["signatureHelpProvider"]; ok {
		t.Fatalf("signatureHelpProvider should be omitted: %s", data)
	}
	if string(decoded.Capabilities["hoverProvider"]) != "true" {
		t.Fatalf("hoverProvider should be preserved: %s", data)
	}
	if _, ok := decoded.Capabilities["completionProvider"]; !ok {
		t.Fatalf("completionProvider should be preserved: %s", data)
	}
	if decoded.ServerInfo.Name != "jsonnet-language-server" || decoded.ServerInfo.Version != "dev" {
		t.Fatalf("serverInfo should be preserved: %s", data)
	}
}
