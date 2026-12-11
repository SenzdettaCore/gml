// https://github.com/SenzdettaCore/gml

package imod

import (
    "fmt"
    "time"
    "io"
    "net/http"
)

func FetchFromNetwork(url string) (string, error) {
    if url == "" {
        return "", fmt.Errorf(
            "fetch URL is empty",
        )
    }

    client := &http.Client{
        Timeout: 100 * time.Second,
    }

    resp, err := client.Get(url)
    if err != nil {
        return "", fmt.Errorf(
            "failed to fetch (error: %w)",
            err,
        )
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf(
            "failed to fetch (status %d)",
            resp.StatusCode,
        )
    }

    bodyBytes, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf(
            "failed to read response (error: %w)",
            err,
        )
    }

    return string(bodyBytes), nil
}

// Copyright (c) 2026 Senzdetta