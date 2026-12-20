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

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/v1/healthz = %d, want 200", rec.Code)
	}

	manRec := httptest.NewRecorder()
	srv.ServeHTTP(manRec, httptest.NewRequest(http.MethodGet, "/v1/manifest", nil))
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

	condReq := httptest.NewRequest(http.MethodGet, "/v1/manifest", nil)
	condReq.Header.Set("If-None-Match", etag)
	condRec := httptest.NewRecorder()
	srv.ServeHTTP(condRec, condReq)
	if condRec.Code != http.StatusNotModified {
		t.Fatalf("conditional /v1/manifest = %d, want 304", condRec.Code)
	}

	workerRec := httptest.NewRecorder()
	srv.ServeHTTP(workerRec, httptest.NewRequest(http.MethodGet, "/v1/client/worker.js", nil))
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
	if got := hex.EncodeToString(sum[:]); got != manifest.ClientPlugin.SHA256 {
		t.Fatalf("worker sha256 = %s, want %s", got, manifest.ClientPlugin.SHA256)
	}

	missingWorker := httptest.NewRecorder()
	srv.ServeHTTP(missingWorker, httptest.NewRequest(http.MethodGet, "/v1/client/missing.js", nil))
	if missingWorker.Code != http.StatusNotFound {
		t.Fatalf("missing worker = %d, want 404", missingWorker.Code)
	}
}

func TestBrowseSearchAndContent(t *testing.T) {
	srv := plugin.NewServer()

	rootReq := httptest.NewRequest(http.MethodGet, "/v1/browse", nil)
	rootReq.Header.Set("X-LongMorse-Language", "es-ES")
	rootRec := httptest.NewRecorder()
	srv.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("/v1/browse = %d, want 200", rootRec.Code)
	}
	var root plugin.BrowseResponse
	if err := json.Unmarshal(rootRec.Body.Bytes(), &root); err != nil {
		t.Fatalf("decode root browse: %v", err)
	}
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

	groupRec := httptest.NewRecorder()
	srv.ServeHTTP(groupRec, httptest.NewRequest(http.MethodGet, "/v1/browse?node=classic-poetry", nil))
	if groupRec.Code != http.StatusOK {
		t.Fatalf("/v1/browse?node=classic-poetry = %d, want 200", groupRec.Code)
	}
	var group plugin.BrowseResponse
	if err := json.Unmarshal(groupRec.Body.Bytes(), &group); err != nil {
		t.Fatalf("decode group browse: %v", err)
	}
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

	searchRec := httptest.NewRecorder()
	srv.ServeHTTP(searchRec, httptest.NewRequest(http.MethodGet, "/v1/search?q=ozymandias", nil))
	if searchRec.Code != http.StatusOK {
		t.Fatalf("/v1/search = %d, want 200", searchRec.Code)
	}
	var search plugin.BrowseResponse
	if err := json.Unmarshal(searchRec.Body.Bytes(), &search); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(search.Nodes) != 1 || search.Nodes[0].ID != "en/poetry/ozymandias" {
		t.Fatalf("unexpected search result: %+v", search.Nodes)
	}

	for _, unitID := range []string{
		"en/gettysburg-address",
		"en/poetry/ozymandias",
		"en/poetry/the-road-not-taken",
		"en/cw-practice",
		"es/becquer-rima-53",
	} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/content/"+unitID, nil))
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

	notFound := httptest.NewRecorder()
	srv.ServeHTTP(notFound, httptest.NewRequest(http.MethodGet, "/v1/content/does-not-exist", nil))
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("missing content = %d, want 404", notFound.Code)
	}
}
