package cmd

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMRDownloadFiles(t *testing.T) {
	mux := setupTest(t)

	mux.HandleFunc("/api/v3/projects/123/merge_request/1/changed_files", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write([]byte("diff content here"))
	})

	_, err := executeCommand("mr", "download-files", "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMRCreateCrossFork(t *testing.T) {
	mux := setupTest(t)

	var got map[string]interface{}
	mux.HandleFunc("/api/v3/projects/123/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":1,"iid":1,"title":"feat: x","target_project_id":456}`))
	})

	_, err := executeCommand("mr", "create",
		"--source-branch", "feature/x",
		"--target-branch", "master",
		"--target-project-id", "456",
		"--title", "feat: x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got["target_project_id"] != float64(456) {
		t.Errorf("target_project_id = %v, want 456", got["target_project_id"])
	}
	if got["source_branch"] != "feature/x" {
		t.Errorf("source_branch = %v, want feature/x", got["source_branch"])
	}
}
