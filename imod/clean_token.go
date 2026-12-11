// https://github.com/SenzdettaCore/gml

package imod

import (
    "strings"
)

func CleanToken(s string) string {
    s = strings.TrimSpace(s)
    s = strings.Trim(s, "\"'")
    return strings.TrimSpace(s)
}

// Copyright (c) 2026 Senzdetta