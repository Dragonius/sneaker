package server

import (
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"

    "github.com/go-chi/chi/v5"
)

func (h *httpServer) tileHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    z := chi.URLParam(r, "z")
    x := chi.URLParam(r, "x")
    y := chi.URLParam(r, "y")

    cacheFile := filepath.Join(
        "tilecache",
        z,
        x,
        y+".png",
    )

    // tile already cached?
    if _, err := os.Stat(cacheFile); err == nil {
        w.Header().Set(
            "Cache-Control",
            "public,max-age=2592000",
        )

        http.ServeFile(w, r, cacheFile)
        return
    }

    upstream := fmt.Sprintf(
        "https://tile.openstreetmap.org/%s/%s/%s.png",
        z, x, y,
    )

    req, _ := http.NewRequest(
        "GET",
        upstream,
        nil,
    )

    req.Header.Set(
        "User-Agent",
        "Sneaker-DCS/1.0",
    )

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }

    defer resp.Body.Close()

    data, err := io.ReadAll(resp.Body)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }

    os.MkdirAll(filepath.Dir(cacheFile), 0755)
    os.WriteFile(cacheFile, data, 0644)

    w.Header().Set(
        "Cache-Control",
        "public,max-age=2592000",
    )

    w.Write(data)
}