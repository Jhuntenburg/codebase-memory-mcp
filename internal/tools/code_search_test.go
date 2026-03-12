package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/DeusData/codebase-memory-mcp/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSearchCode_UsesSessionRootForSessionProject(t *testing.T) {
	tmpDir := t.TempDir()
	router, err := store.NewRouterWithDir(filepath.Join(tmpDir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(router.CloseAll)

	projectName := "test-project"
	st, err := router.ForProject(projectName)
	if err != nil {
		t.Fatal(err)
	}

	staleRoot := filepath.Join(tmpDir, "stale")
	currentRoot := filepath.Join(tmpDir, "current")
	if err := os.MkdirAll(staleRoot, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(currentRoot, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(staleRoot, "main.go"), []byte("package main\n\n// old-marker\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(currentRoot, "main.go"), []byte("package main\n\n// current-marker\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := st.UpsertProject(projectName, staleRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpsertNode(&store.Node{
		Project:       projectName,
		Label:         "File",
		Name:          "main.go",
		QualifiedName: "test-project.main.go",
		FilePath:      "main.go",
	}); err != nil {
		t.Fatal(err)
	}

	srv := &Server{
		router:         router,
		handlers:       make(map[string]mcp.ToolHandler),
		sessionProject: projectName,
		sessionRoot:    currentRoot,
	}

	rawArgs, _ := json.Marshal(map[string]any{"pattern": "current-marker"})
	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "search_code",
			Arguments: rawArgs,
		},
	}

	result, err := srv.handleSearchCode(context.Background(), req)
	if err != nil {
		t.Fatalf("handleSearchCode error: %v", err)
	}
	if len(result.Content) == 0 {
		t.Fatal("empty result content")
	}

	tc, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}

	var data map[string]any
	if err := json.Unmarshal([]byte(tc.Text), &data); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}

	matches, ok := data["matches"].([]any)
	if !ok {
		t.Fatalf("expected matches array, got %T", data["matches"])
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d (%v)", len(matches), matches)
	}
	match, ok := matches[0].(map[string]any)
	if !ok {
		t.Fatalf("expected match object, got %T", matches[0])
	}
	if match["content"] != "// current-marker" {
		t.Fatalf("expected search to read current worktree, got %v", match["content"])
	}
}
