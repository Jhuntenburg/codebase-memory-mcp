package tools

import "fmt"

// resolveProjectRoot returns the effective filesystem root for on-disk operations.
// For the active session project, prefer the current session root so file reads and
// git operations happen in the current worktree even when the shared DB was last
// indexed from a different worktree.
func (s *Server) resolveProjectRoot(project string) (string, error) {
	if project == "*" || project == "all" {
		return "", fmt.Errorf("cross-project queries are not supported; use list_projects to find a specific project name, or omit the project parameter to use the current session project")
	}

	projName := s.resolveProjectName(project)
	if projName == "" {
		return "", fmt.Errorf("no projects indexed")
	}

	// For the active session project, always use the current worktree root.
	if s.sessionRoot != "" && projName == s.sessionProject {
		return s.sessionRoot, nil
	}

	if !s.router.HasProject(projName) {
		return "", fmt.Errorf("project %q not found; use list_projects to see available projects", projName)
	}

	st, err := s.router.ForProject(projName)
	if err != nil {
		return "", err
	}

	projects, err := st.ListProjects()
	if err != nil {
		return "", err
	}
	if len(projects) == 0 {
		return "", fmt.Errorf("no projects indexed")
	}
	return projects[0].RootPath, nil
}
