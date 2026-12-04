// Copyright 2026 datpaq. Licensed under Apache-2.0. See LICENSE.

package mcp

import (
	"context"
	"testing"

	"github.com/datpaq/cli/internal/cli"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestNormalizeDeclaredArgs(t *testing.T) {
	ep := cli.APIEndpoint{Params: []cli.APIParam{
		{Flag: "iban", In: "path"},
		{Flag: "min-cap", Type: "float"},
		{Flag: "file", In: "body", Type: "file"},
	}}
	args := map[string]any{"iban": "DE89 3704", "min_cap": float64(100000000000), "file": "/etc/passwd"}
	normalizeDeclaredArgs(ep, args)
	if args["iban"] != "DE89%203704" {
		t.Errorf("iban = %v, want URL-escaped path value", args["iban"])
	}
	if args["min_cap"] != "100000000000" {
		t.Errorf("min_cap = %v, want plain decimal", args["min_cap"])
	}
	if args["file"] != "/etc/passwd" {
		t.Errorf("file = %v, want unchanged (MCP must not read local files)", args["file"])
	}
}

func TestDeclaredAPIToolsRegisteredWithParams(t *testing.T) {
	s := server.NewMCPServer("test", "0")
	RegisterTools(s)
	for _, g := range cli.DeclaredAPIGroups() {
		for _, ep := range g.Endpoints {
			name := declaredToolName(g.Name, ep)
			tool := s.GetTool(name)
			if tool == nil {
				t.Errorf("MCP tool %q not registered", name)
				continue
			}
			for _, p := range ep.Params {
				if _, ok := tool.Tool.InputSchema.Properties[declaredPublicName(p)]; !ok {
					t.Errorf("MCP tool %q missing param %q", name, declaredPublicName(p))
				}
			}
		}
	}
}

func TestBlogLatestMCPToolAndRangeCheck(t *testing.T) {
	s := server.NewMCPServer("test", "0")
	RegisterTools(s)
	if s.GetTool("blog_posts_latest") == nil {
		t.Fatal("blog_posts_latest MCP tool not registered")
	}
	var posts cli.APIEndpoint
	for _, g := range cli.DeclaredAPIGroups() {
		for _, ep := range g.Endpoints {
			if g.Name == "blog" && ep.Name == "posts" {
				posts = ep
			}
		}
	}
	if _, ok := s.GetTool("blog_posts").Tool.InputSchema.Properties["limit"].(map[string]any)["maximum"]; !ok {
		t.Error("blog_posts limit schema missing maximum")
	}
	req := mcplib.CallToolRequest{}
	req.Params.Arguments = map[string]any{"limit": float64(0)}
	res, err := declaredHandler(posts)(context.Background(), req)
	if err != nil || res == nil || !res.IsError {
		t.Fatalf("limit=0: want tool error result, got res=%+v err=%v", res, err)
	}
}
