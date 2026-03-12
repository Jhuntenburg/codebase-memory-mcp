package tools

import (
	"path/filepath"
	"testing"

	"github.com/DeusData/codebase-memory-mcp/internal/store"
)

func TestResolveDetectRepo_UsesSessionRootForSessionProject(t *testing.T) {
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
	if err := st.UpsertProject(projectName, staleRoot); err != nil {
		t.Fatal(err)
	}

	srv := &Server{
		router:         router,
		sessionProject: projectName,
		sessionRoot:    currentRoot,
	}

	_, repoPath, projName, toolErr := srv.resolveDetectRepo(projectName)
	if toolErr != nil {
		t.Fatalf("resolveDetectRepo returned error: %#v", toolErr)
	}
	if projName != projectName {
		t.Fatalf("expected project name %q, got %q", projectName, projName)
	}
	if repoPath != currentRoot {
		t.Fatalf("expected detect_changes repo path %q, got %q", currentRoot, repoPath)
	}
}
