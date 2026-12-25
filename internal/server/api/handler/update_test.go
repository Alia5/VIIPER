package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	handlerTest "github.com/Alia5/VIIPER/internal/_testing"
	"github.com/Alia5/VIIPER/internal/install"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/internal/server/api/handler"
	"github.com/Alia5/VIIPER/internal/server/usb"
	"github.com/Alia5/VIIPER/viiperclient"
)

func TestUpdate(t *testing.T) {
	type testCase struct {
		name           string
		version        string
		prerelease     bool
		releaseStatus  int
		downloadStatus int
		expected       string
		expectedUpdate bool
	}

	cases := []testCase{
		{
			name:          "up to date",
			version:       "v0.0.2",
			releaseStatus: http.StatusOK,
			expected:      `"updatingTo":""`,
		},
		{
			name:           "newer release",
			version:        "v0.0.1",
			releaseStatus:  http.StatusOK,
			downloadStatus: http.StatusOK,
			expected:       `"updatingTo":"v0.0.2"`,
			expectedUpdate: true,
		},
		{
			name:           "newer prerelease",
			version:        "v0.0.2",
			prerelease:     true,
			downloadStatus: http.StatusOK,
			expected:       `"updatingTo":"dev-snapshot"`,
			expectedUpdate: true,
		},
		{
			name:          "release check fails",
			version:       "v0.0.1",
			releaseStatus: http.StatusForbidden,
			expected:      `"status":500`,
		},
		{
			name:           "download fails",
			version:        "v0.0.1",
			releaseStatus:  http.StatusOK,
			downloadStatus: http.StatusNotFound,
			expected:       `"status":500`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			github := http.NewServeMux()
			github.HandleFunc("GET /releases/latest", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.releaseStatus)
				fmt.Fprint(w, `{"tag_name":"v0.0.2"}`)
			})
			github.HandleFunc("GET /releases", func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, `[{"tag_name":"v0.0.2","name":"VIIPER v0.0.2"},{"tag_name":"dev-snapshot","name":"Dev Build v0.0.2-6-gabcdef0","prerelease":true}]`)
			})
			github.HandleFunc("GET /download/", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.downloadStatus)
				fmt.Fprint(w, "new")
			})
			githubServer := httptest.NewServer(github)
			defer githubServer.Close()

			exe := filepath.Join(t.TempDir(), "viiper")
			assert.NoError(t, os.WriteFile(exe, []byte("old"), 0o755))
			target := install.Target{
				Source:     exe,
				Version:    tc.version,
				Prerelease: tc.prerelease,
				API:        githubServer.URL,
				Assets:     githubServer.URL + "/download",
				TempDir:    t.TempDir(),
			}
			viiperRestarted := make(chan struct{})
			addr, _, done := handlerTest.StartAPIServer(t, func(r *api.Router, _ *usb.Server, _ *api.Server) {
				r.Register("update", handler.Update(target.StartUpdate, func() {
					close(viiperRestarted)
				}))
			})
			defer done()

			line, err := viiperclient.NewTransport(addr).Do("update", nil, nil)
			assert.NoError(t, err)
			assert.Contains(t, line, tc.expected)
			content, err := os.ReadFile(exe)
			assert.NoError(t, err)
			if !tc.expectedUpdate {
				assert.Equal(t, "old", string(content))
				return
			}
			assert.Equal(t, "new", string(content))
			<-viiperRestarted
		})
	}
}

func TestUpdateAlreadyRunning(t *testing.T) {
	addr, _, done := handlerTest.StartAPIServer(t, func(r *api.Router, _ *usb.Server, _ *api.Server) {
		r.Register("update", handler.Update(func() (string, error) {
			return "", install.ErrUpdateRunning
		}, func() {}))
	})
	defer done()

	line, err := viiperclient.NewTransport(addr).Do("update", nil, nil)
	assert.NoError(t, err)
	assert.Contains(t, line, `"status":409`)
}
