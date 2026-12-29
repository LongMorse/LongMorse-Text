package plugin_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LongMorse/LongMorse-Text/internal/plugin"
)

func TestHealthzAndManifest(t *testing.T) {
	srv := plugin.NewServer()

	rec := doRequest(srv, http.MethodGet, "/v1/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/v1/healthz = %d, want 200", rec.Code)
	}

	manifest, etag := assertManifest(t, srv)

	condRec := doRequest(srv, http.MethodGet, "/v1/manifest", map[string]string{"If-None-Match": etag})
	if condRec.Code != http.StatusNotModified {
		t.Fatalf("conditional /v1/manifest = %d, want 304", condRec.Code)
	}

	assertWorkerScript(t, srv, manifest.ClientPlugin.SHA256)

	missingWorker := doRequest(srv, http.MethodGet, "/v1/client/missing.js", nil)
	if missingWorker.Code != http.StatusNotFound {
		t.Fatalf("missing worker = %d, want 404", missingWorker.Code)
	}
}

func doRequest(srv *plugin.Server, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func assertManifest(t *testing.T, srv *plugin.Server) (plugin.PluginManifest, string) {
	t.Helper()

	manRec := doRequest(srv, http.MethodGet, "/v1/manifest", nil)
	if manRec.Code != http.StatusOK {
		t.Fatalf("/v1/manifest = %d, want 200", manRec.Code)
	}
	etag := manRec.Header().Get("ETag")
	if etag == "" || !strings.HasPrefix(etag, `"text-`) {
		t.Fatalf("unexpected or missing ETag on /v1/manifest: %q", etag)
	}

	var manifest plugin.PluginManifest
	if err := json.Unmarshal(manRec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if plugin.PluginID != "text" {
		t.Fatalf("plugin.PluginID = %q, want %q", plugin.PluginID, "text")
	}
	if manifest.ID != plugin.PluginID || !manifest.Capabilities.Browse || !manifest.Capabilities.Search {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if len(manifest.Capabilities.LocalExtensions) != 2 ||
		manifest.Capabilities.LocalExtensions[0] != ".txt" ||
		manifest.Capabilities.LocalExtensions[1] != ".md" {
		t.Fatalf("unexpected localExtensions: %v", manifest.Capabilities.LocalExtensions)
	}
	if manifest.ClientPlugin == nil || manifest.ClientPlugin.Entry != "/v1/client/worker.js" {
		t.Fatalf("unexpected clientPlugin: %+v", manifest.ClientPlugin)
	}
	return manifest, etag
}

func assertWorkerScript(t *testing.T, srv *plugin.Server, wantSHA256 string) {
	t.Helper()

	workerRec := doRequest(srv, http.MethodGet, "/v1/client/worker.js", nil)
	if workerRec.Code != http.StatusOK {
		t.Fatalf("/v1/client/worker.js = %d, want 200", workerRec.Code)
	}
	if ct := workerRec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("unexpected worker Content-Type: %q", ct)
	}
	if !strings.Contains(workerRec.Body.String(), `const PLUGIN_ID = "text";`) {
		t.Fatalf("worker script missing normalized PLUGIN_ID constant")
	}
	sum := sha256.Sum256(workerRec.Body.Bytes())
	if got := hex.EncodeToString(sum[:]); got != wantSHA256 {
		t.Fatalf("worker sha256 = %s, want %s", got, wantSHA256)
	}
}

func TestBrowseSearchAndContent(t *testing.T) {
	srv := plugin.NewServer()

	assertRootBrowse(t, srv)
	assertClassicPoetryGroup(t, srv)
	assertSearchOzymandias(t, srv)

	for _, unitID := range []string{
		"en/gettysburg-address",
		"en/poetry/ozymandias",
		"en/poetry/the-road-not-taken",
		"en/cw-practice",
		"es/becquer-rima-53",
	} {
		assertUnitContent(t, srv, unitID)
	}

	notFound := doRequest(srv, http.MethodGet, "/v1/content/does-not-exist", nil)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("missing content = %d, want 404", notFound.Code)
	}
}

func getBrowse(t *testing.T, srv *plugin.Server, target string, headers map[string]string, label string) plugin.BrowseResponse {
	t.Helper()

	rec := doRequest(srv, http.MethodGet, target, headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s = %d, want 200", target, rec.Code)
	}
	var resp plugin.BrowseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode %s: %v", label, err)
	}
	return resp
}

func assertRootBrowse(t *testing.T, srv *plugin.Server) {
	t.Helper()

	root := getBrowse(t, srv, "/v1/browse", map[string]string{"X-LongMorse-Language": "es-ES"}, "root browse")
	if len(root.Nodes) < 4 || root.Nodes[0].Language != "es" {
		t.Fatalf("expected Spanish work prioritized first, got %+v", root.Nodes)
	}
	for _, n := range root.Nodes {
		if n.ID == "classic-poetry" {
			if n.Kind != "group" || n.LibraryEntry == nil || *n.LibraryEntry || n.Title != "Classic Poetry" {
				t.Fatalf("unexpected classic-poetry browse folder node: %+v", n)
			}
			continue
		}
		if n.Kind == "unit" && (n.LibraryEntry == nil || !*n.LibraryEntry || n.Acquisition != "download") {
			t.Fatalf("expected standalone unit %s to have libraryEntry=true & acquisition=download, got %+v", n.ID, n)
		}
	}
}

func assertClassicPoetryGroup(t *testing.T, srv *plugin.Server) {
	t.Helper()

	group := getBrowse(t, srv, "/v1/browse?node=classic-poetry", nil, "group browse")
	if len(group.Nodes) != 2 {
		t.Fatalf("expected 2 classic poems, got %d", len(group.Nodes))
	}
	if group.Nodes[0].WorkID == group.Nodes[1].WorkID {
		t.Fatalf("expected distinct workIds for standalone poems, both got %q", group.Nodes[0].WorkID)
	}
	for _, poem := range group.Nodes {
		if poem.LibraryEntry == nil || !*poem.LibraryEntry || poem.Acquisition != "download" {
			t.Fatalf("poem %s missing libraryEntry=true / acquisition=download: %+v", poem.ID, poem)
		}
	}
}

func assertSearchOzymandias(t *testing.T, srv *plugin.Server) {
	t.Helper()

	search := getBrowse(t, srv, "/v1/search?q=ozymandias", nil, "search")
	if len(search.Nodes) != 1 || search.Nodes[0].ID != "en/poetry/ozymandias" {
		t.Fatalf("unexpected search result: %+v", search.Nodes)
	}
}

func assertUnitContent(t *testing.T, srv *plugin.Server, unitID string) {
	t.Helper()

	rec := doRequest(srv, http.MethodGet, "/v1/content/"+unitID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/v1/content/%s = %d, want 200", unitID, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/vnd.longmorse.doc+json" {
		t.Fatalf("content-type for %s = %q", unitID, ct)
	}
	var doc plugin.LongMorseDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode doc %s: %v", unitID, err)
	}
	if doc.Header == nil || doc.Header.AnnounceInMorse != "" {
		t.Fatalf("doc %s unexpectedly announces title in Morse: %+v", unitID, doc.Header)
	}
	if strings.Contains(rec.Body.String(), "--") {
		t.Fatalf("doc %s unexpectedly contains raw ASCII '--'", unitID)
	}
	if len(doc.Blocks) == 0 || doc.Blocks[0].Kind == "heading" {
		t.Fatalf("doc %s starts with unexpected heading block: %+v", unitID, doc.Blocks)
	}
}
