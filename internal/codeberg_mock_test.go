package internal

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jonhadfield/githosts-utils/v2"
	"github.com/stretchr/testify/require"
)

// newCodebergMockAPI returns an httptest server that answers Forgejo
// GET /api/v1/user/repos with the supplied repositories. Each repo's clone_url
// points at the local git fixture server so the subsequent clone is fully
// local. The backup path is derived from the clone URL host plus owner/name.
func newCodebergMockAPI(t *testing.T, owner, fixtureBaseURL string, names []string) *httptest.Server {
	t.Helper()

	repos := make([]map[string]any, 0, len(names))
	for _, name := range names {
		repos = append(repos, map[string]any{
			"name":      name,
			"full_name": owner + "/" + name,
			"clone_url": fixtureBaseURL + "/" + name + ".git",
			"ssh_url":   "",
			"owner": map[string]any{
				"login": owner,
			},
		})
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/user/repos", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "token mock-token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.MarshalWrite(w, repos))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

// TestCodebergRepositoryBackupWithMockAPI exercises the full Codeberg backup
// path — repo enumeration, clone and bundle creation — against a mock Forgejo
// API and a local git fixture, so it is deterministic and needs no token or
// live Codeberg.
func TestCodebergRepositoryBackupWithMockAPI(t *testing.T) {
	const owner = "mockuser"

	t.Setenv("CODEBERG_WORKER_DELAY", "0")

	names := []string{"repo-one", "repo-two"}

	fixtureURL := newGitFixtureServer(t, names)
	api := newCodebergMockAPI(t, owner, fixtureURL, names)

	backupDir := t.TempDir()

	codebergHost, err := githosts.NewCodebergHost(githosts.NewCodebergHostInput{
		Caller:          AppName,
		APIURL:          api.URL + "/api/v1",
		BackupDir:       backupDir,
		Token:           "mock-token",
		BackupsToRetain: 1,
	})
	require.NoError(t, err)

	result := codebergHost.Backup()
	require.Nil(t, result.Error)
	require.Len(t, result.BackupResults, len(names))

	for _, r := range result.BackupResults {
		require.Nil(t, r.Error)
	}

	fixture, err := url.Parse(fixtureURL)
	require.NoError(t, err)

	for _, name := range names {
		repoDir := filepath.Join(backupDir, fixture.Host, owner, name)
		require.DirExists(t, repoDir)

		entries, rErr := os.ReadDir(repoDir)
		require.NoError(t, rErr)
		require.Len(t, entries, 1)
		require.Regexp(t, regexp.MustCompile(fmt.Sprintf(`^%s\.\d{14}\.bundle$`, regexp.QuoteMeta(name))), entries[0].Name())
	}
}
