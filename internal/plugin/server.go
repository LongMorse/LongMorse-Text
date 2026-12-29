package plugin

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type ManifestCapabilities struct {
	Browse          bool     `json:"browse"`
	Search          bool     `json:"search"`
	LocalExtensions []string `json:"localExtensions"`
	UserCleanup     bool     `json:"userCleanup"`
}

type ClientPlugin struct {
	Entry  string   `json:"entry"`
	SHA256 string   `json:"sha256"`
	Assets []string `json:"assets"`
}

type PluginManifest struct {
	APIVersion                   int                  `json:"apiVersion"`
	ID                           string               `json:"id"`
	Version                      string               `json:"version"`
	DisplayName                  string               `json:"displayName"`
	MinCoreDocumentSchemaVersion int                  `json:"minCoreDocumentSchemaVersion"`
	MaxCoreDocumentSchemaVersion int                  `json:"maxCoreDocumentSchemaVersion"`
	RequiresAuthenticatedUser    bool                 `json:"requiresAuthenticatedUser"`
	Capabilities                 ManifestCapabilities `json:"capabilities"`
	SettingsSchema               map[string]any       `json:"settingsSchema,omitempty"`
	ClientPlugin                 *ClientPlugin        `json:"clientPlugin,omitempty"`
}

type BrowseNode struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"`
	Title            string `json:"title"`
	Subtitle         string `json:"subtitle,omitempty"`
	WorkID           string `json:"workId"`
	WorkTitle        string `json:"workTitle"`
	Language         string `json:"language,omitempty"`
	Role             string `json:"role,omitempty"`
	ContentType      string `json:"contentType,omitempty"`
	ByteSizeEstimate int    `json:"byteSizeEstimate,omitempty"`
	LibraryEntry     *bool  `json:"libraryEntry,omitempty"`
	Acquisition      string `json:"acquisition,omitempty"`
	Downloadable     *bool  `json:"downloadable,omitempty"`
}

type BrowseResponse struct {
	Nodes      []BrowseNode `json:"nodes"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

type Server struct {
	samples      []sampleEntry
	byUnitID     map[string]sampleEntry
	manifestJSON []byte
	manifestETag string
}

func NewServer() *Server {
	samples := buildSamples()
	byUnitID := make(map[string]sampleEntry, len(samples))
	for _, s := range samples {
		byUnitID[s.unitID] = s
	}

	manifest := PluginManifest{
		APIVersion:                   1,
		ID:                           PluginID,
		Version:                      "0.1.0",
		DisplayName:                  "Sample & Plain Text",
		MinCoreDocumentSchemaVersion: 1,
		MaxCoreDocumentSchemaVersion: 1,
		RequiresAuthenticatedUser:    false,
		Capabilities: ManifestCapabilities{
			Browse:          true,
			Search:          true,
			LocalExtensions: []string{".txt", ".md"},
			UserCleanup:     false,
		},
		SettingsSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"showMarkers": map[string]any{
					"type":  "boolean",
					"scope": "global",
					"label": map[string]string{
						"en": "Show paragraph numbers",
						"es": "Mostrar números de párrafo",
					},
					"default": true,
					"presentation": map[string]string{
						"annotationType": "marker",
						"whenFalse":      "hide",
					},
				},
			},
		},
		ClientPlugin: &ClientPlugin{
			Entry:  "/v1/client/worker.js",
			SHA256: workerSHA256,
			Assets: []string{"/v1/client/worker.js"},
		},
	}

	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		panic(err)
	}

	return &Server{
		samples:      samples,
		byUnitID:     byUnitID,
		manifestJSON: manifestJSON,
		manifestETag: fmt.Sprintf(`"%s-0.1.0-%s"`, PluginID, workerSHA256[:12]),
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	switch {
	case path == "/v1/healthz":
		writeBytes(w, "application/json", http.StatusOK, []byte(`{"status":"ok"}`))
	case path == "/v1/manifest":
		s.handleManifest(w, r)
	case path == "/v1/browse":
		s.handleBrowse(w, r)
	case path == "/v1/search":
		s.handleSearch(w, r)
	case strings.HasPrefix(path, "/v1/content/"):
		s.handleContent(w, strings.TrimPrefix(path, "/v1/content/"))
	case path == "/v1/client/worker.js":
		writeBytes(w, "application/javascript; charset=utf-8", http.StatusOK, workerSource)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", s.manifestETag)
	if match := strings.TrimSpace(r.Header.Get("If-None-Match")); match == s.manifestETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeBytes(w, "application/json", http.StatusOK, s.manifestJSON)
}

func boolPtr(v bool) *bool { return &v }

func primaryLanguage(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("X-LongMorse-Language"))
	if raw == "" {
		return "en"
	}
	parts := strings.SplitN(raw, "-", 2)
	return strings.ToLower(parts[0])
}

func sampleToUnitNode(entry sampleEntry) BrowseNode {
	return BrowseNode{
		ID:               entry.unitID,
		Kind:             "unit",
		Title:            entry.title,
		Subtitle:         entry.subtitle,
		WorkID:           entry.workID,
		WorkTitle:        entry.workTitle,
		Language:         entry.language,
		Role:             entry.doc.Role,
		ContentType:      "application/vnd.longmorse.doc+json",
		ByteSizeEstimate: len(entry.encodedJSON),
		LibraryEntry:     boolPtr(true),
		Acquisition:      "download",
	}
}

func (s *Server) handleBrowse(w http.ResponseWriter, r *http.Request) {
	nodeID := strings.TrimSpace(r.URL.Query().Get("node"))
	prefLang := primaryLanguage(r)

	var nodes []BrowseNode
	if nodeID == "" {
		nodes = s.rootBrowseNodes()
	} else {
		nodes = s.groupBrowseNodes(nodeID)
	}

	if len(nodes) == 0 && nodeID != "" {
		http.NotFound(w, r)
		return
	}

	ordered := orderByLanguage(nodes, prefLang)
	writeJSON(w, http.StatusOK, BrowseResponse{Nodes: ordered})
}

func (s *Server) rootBrowseNodes() []BrowseNode {
	var nodes []BrowseNode
	groupAdded := false
	for _, entry := range s.samples {
		if entry.groupID == "" {
			nodes = append(nodes, sampleToUnitNode(entry))
			continue
		}
		if groupAdded {
			continue
		}
		groupAdded = true
		nodes = append(nodes, BrowseNode{
			ID:           entry.groupID,
			Kind:         "group",
			Title:        "Classic Poetry",
			Subtitle:     "2 classic poems · <AA> verse practice",
			WorkID:       "classic-poetry",
			WorkTitle:    "Classic Poetry",
			Language:     "en",
			LibraryEntry: boolPtr(false),
		})
	}
	return nodes
}

func (s *Server) groupBrowseNodes(nodeID string) []BrowseNode {
	var nodes []BrowseNode
	for _, entry := range s.samples {
		if entry.groupID == nodeID {
			nodes = append(nodes, sampleToUnitNode(entry))
		}
	}
	return nodes
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	prefLang := primaryLanguage(r)
	nodes := make([]BrowseNode, 0)
	for _, entry := range s.samples {
		if q == "" || strings.Contains(entry.searchBlob, q) {
			nodes = append(nodes, sampleToUnitNode(entry))
		}
	}
	writeJSON(w, http.StatusOK, BrowseResponse{Nodes: orderByLanguage(nodes, prefLang)})
}

func (s *Server) handleContent(w http.ResponseWriter, unitID string) {
	entry, ok := s.byUnitID[unitID]
	if !ok {
		http.NotFound(w, nil)
		return
	}
	writeBytes(w, "application/vnd.longmorse.doc+json", http.StatusOK, entry.encodedJSON)
}

func orderByLanguage(nodes []BrowseNode, prefLang string) []BrowseNode {
	if len(nodes) <= 1 {
		return nodes
	}
	first := make([]BrowseNode, 0, len(nodes))
	rest := make([]BrowseNode, 0, len(nodes))
	for _, n := range nodes {
		if strings.EqualFold(n.Language, prefLang) {
			first = append(first, n)
		} else {
			rest = append(rest, n)
		}
	}
	return append(first, rest...)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeBytes(w, "application/json", status, raw)
}

func writeBytes(w http.ResponseWriter, contentType string, status int, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		log.Printf("response write error: %v", err)
	}
}
