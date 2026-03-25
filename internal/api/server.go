package api

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gvauter/gemara-playground/internal/config"
	"github.com/gvauter/gemara-playground/internal/converter"
	"github.com/gvauter/gemara-playground/internal/examples"
	"github.com/gvauter/gemara-playground/internal/gemara"
)

type Server struct {
	cfg    *config.Config
	router *chi.Mux
	shares sync.Map
}

func NewServer(cfg *config.Config, frontendFS fs.FS) *Server {
	s := &Server{cfg: cfg}
	s.router = chi.NewRouter()
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Compress(5))

	s.router.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Post("/validate", s.handleValidate)
		r.Get("/examples", s.handleListExamples)
		r.Get("/examples/{id}", s.handleGetExample)
		r.Get("/schema", s.handleSchema)
		r.Get("/lexicon", s.handleLexicon)
		r.Post("/convert", s.handleConvert)
		r.Post("/share", s.handleCreateShare)
		r.Get("/share/{id}", s.handleGetShare)
	})

	if frontendFS != nil {
		s.serveFrontend(frontendFS)
	}

	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) serveFrontend(frontendFS fs.FS) {
	fileServer := http.FileServerFS(frontendFS)
	s.router.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(frontendFS, path); err != nil {
			// SPA fallback
			r.URL.Path = "/"
			path = "index.html"
		}
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content    string `json:"content"`
		Definition string `json:"definition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Content == "" || req.Definition == "" {
		writeError(w, http.StatusBadRequest, "content and definition are required")
		return
	}

	client, err := gemara.NewClient(r.Context(), s.cfg)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "gemara-mcp not available: "+err.Error())
		return
	}
	defer client.Close()

	result, err := client.Validate(r.Context(), req.Content, req.Definition)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleListExamples(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, examples.List())
}

func (s *Server) handleGetExample(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ex := examples.Get(id)
	if ex == nil {
		writeError(w, http.StatusNotFound, "example not found")
		return
	}
	writeJSON(w, http.StatusOK, ex)
}

func (s *Server) handleSchema(w http.ResponseWriter, r *http.Request) {
	client, err := gemara.NewClient(r.Context(), s.cfg)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "gemara-mcp not available: "+err.Error())
		return
	}
	defer client.Close()

	content, err := client.ReadResource(r.Context(), "gemara://schema/definitions")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"content": content})
}

func (s *Server) handleLexicon(w http.ResponseWriter, r *http.Request) {
	client, err := gemara.NewClient(r.Context(), s.cfg)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "gemara-mcp not available: "+err.Error())
		return
	}
	defer client.Close()

	content, err := client.ReadResource(r.Context(), "gemara://lexicon")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"content": content})
}

func (s *Server) handleConvert(w http.ResponseWriter, r *http.Request) {
	maxBytes := int64(s.cfg.MaxFileSizeMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeError(w, http.StatusBadRequest, "file too large or invalid form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	layer := r.FormValue("layer")
	if layer == "" {
		layer = "control-catalog"
	}

	content, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read file")
		return
	}

	slog.Info("converting document", "filename", header.Filename, "layer", layer, "size", len(content))

	result, err := converter.Convert(r.Context(), content, header.Filename, layer, s.cfg)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "unsupported") {
			writeError(w, http.StatusUnsupportedMediaType, errMsg)
		} else if strings.Contains(errMsg, "parse error") {
			writeError(w, http.StatusBadRequest, errMsg)
		} else {
			writeError(w, http.StatusInternalServerError, errMsg)
		}
		return
	}

	resp := map[string]any{
		"artifact_yaml":   result.ArtifactYAML,
		"artifact_type":   result.ArtifactType,
		"source_filename": result.SourceFilename,
	}

	// Validate the result via gemara-mcp
	client, err := gemara.NewClient(r.Context(), s.cfg)
	if err == nil {
		defer client.Close()
		definition := "#" + result.ArtifactType
		vr, err := client.Validate(r.Context(), result.ArtifactYAML, definition)
		if err == nil {
			resp["validation_passed"] = vr.Valid
			resp["validation_errors"] = vr.Errors
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content    string `json:"content"`
		Definition string `json:"definition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	data, _ := json.Marshal(req)
	hash := sha256.Sum256(data)
	id := fmt.Sprintf("%x", hash[:4])

	s.shares.Store(id, string(data))

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	url := fmt.Sprintf("%s://%s/?share=%s", scheme, r.Host, id)

	writeJSON(w, http.StatusOK, map[string]string{"id": id, "url": url})
}

func (s *Server) handleGetShare(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	data, ok := s.shares.Load(id)
	if !ok {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}

	var state map[string]any
	if err := json.Unmarshal([]byte(data.(string)), &state); err != nil {
		writeError(w, http.StatusInternalServerError, "corrupt share data")
		return
	}

	writeJSON(w, http.StatusOK, state)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
