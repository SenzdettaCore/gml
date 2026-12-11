// https://github.com/SenzdettaCore/gml

package imod

import (
    "strings"
)

func IsYearPLC(placeholder string) bool {
    lower := strings.ToLower(
        strings.TrimSpace(placeholder),
    )

    return lower == "<year>" || lower == "<yyyy>"
}

// Copyright (c) 2026 Senzdetta