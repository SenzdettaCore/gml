// https://github.com/SenzdettaCore/gml

package imod

import (
    "strings"
    "fmt"
    "path"
)

func LoadEmbeddedLicense(licenseName string) (string, error) {
    candidates := []string{
        path.Join(
            "license",
            licenseName+".txt",
        ),
        path.Join(
            "license",
            strings.ToLower(licenseName)+".txt",
        ),
    }

    for _, p := range candidates {
        data, err := EmbeddedLicenses.ReadFile(p)
        if err == nil {
            return string(data), nil
        }
    }

    return "", fmt.Errorf(
        "embedded license for %q not found",
        licenseName,
    )
}

// Copyright (c) 2026 Senzdetta