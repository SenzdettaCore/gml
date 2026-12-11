// https://github.com/SenzdettaCore/gml

package imod

import (
    "strings"
)

func ParseReplaceRule(raw string) *ReplaceRule {
    cleaned := CleanToken(raw)
    if cleaned == "" {
        return nil
    }

    parts := strings.Split(cleaned, ",")
    target := strings.ToLower(CleanToken(parts[0]))
    if target == "" {
        return nil
    }

    var placeholders []string
    for _, p := range parts[1:] {
        ph := CleanToken(p)
        if ph != "" {
            placeholders = append(placeholders, ph)
        }
    }

    if len(placeholders) == 0 {
        return nil
    }

    return &ReplaceRule{
        Target: target,
        Placeholders: placeholders,
    }
}

// Copyright (c) 2026 Senzdetta