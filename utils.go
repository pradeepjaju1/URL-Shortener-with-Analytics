package main

import (
    "encoding/json"
    "errors"
    "log"
    "net/http"
    "strconv"
    "strings"

    "github.com/go-chi/chi/v5"
)

type Service struct {
    repo    *Repository
    codeLen int
}

func NewService(repo *Repository) *Service {
    return &Service{repo: repo, codeLen: 6}
}

func (s *Service) ShortenHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    var payload struct{ URL string `json:"url"` }
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || strings.TrimSpace(payload.URL) == "" {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }
    longURL := strings.TrimSpace(payload.URL)
    if existing, err := s.repo.GetByLongURL(ctx, longURL); err == nil {
        writeJSON(w, http.StatusOK, map[string]string{"short_url": shortURLFor(r, existing.ShortCode)})
        return
    }
    maxAttempts := 5
    var code string
    var mapping *URLMapping
    var err error
    for i := 0; i < maxAttempts; i++ {
        salt := ""
        if i > 0 {
            salt = strconv.Itoa(i)
        }
        code = generateHashCode(longURL, s.codeLen, salt)
        mapping, err = s.repo.InsertMapping(ctx, code, longURL)
        if err == nil || errors.Is(err, ErrLongURLExists) {
            break
        }
        if errors.Is(err, ErrShortCodeCollision) {
            continue
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        log.Printf("insert error: %v", err)
        return
    }
    if mapping == nil {
        http.Error(w, "could not create short url", http.StatusInternalServerError)
        return
    }
    _ = s.repo.CacheSet(ctx, mapping.ShortCode, mapping.LongURL)
    writeJSON(w, http.StatusOK, map[string]string{"short_url": shortURLFor(r, mapping.ShortCode)})
}

func (s *Service) RedirectHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    code := chi.URLParam(r, "code")
    if code == "" {
        http.NotFound(w, r)
        return
    }
    longURL, err := s.repo.CacheGet(ctx, code)
    if err == nil && longURL != "" {
        _ = s.repo.IncrementClicks(ctx, code)
        http.Redirect(w, r, longURL, http.StatusFound)
        return
    }
    mapping, err := s.repo.GetByCode(ctx, code)
    if err != nil {
        http.NotFound(w, r)
        return
    }
    _ = s.repo.CacheSet(ctx, mapping.ShortCode, mapping.LongURL)
    _ = s.repo.IncrementClicks(ctx, mapping.ShortCode)
    http.Redirect(w, r, mapping.LongURL, http.StatusFound)
}

func (s *Service) StatsHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    code := chi.URLParam(r, "code")
    if code == "" {
        http.NotFound(w, r)
        return
    }
    mapping, err := s.repo.GetByCode(ctx, code)
    if err != nil {
        http.NotFound(w, r)
        return
    }
    writeJSON(w, http.StatusOK, mapping)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}

func shortURLFor(r *http.Request, code string) string {
    host := r.Host
    if host == "" {
        host = "localhost:8080"
    }
    scheme := "http"
    if r.TLS != nil {
        scheme = "https"
    }
    return scheme + "://" + host + "/" + code
}
