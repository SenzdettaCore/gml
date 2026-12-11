// https://github.com/SenzdettaCore/gml

package imod

import (
    "strings"
    "os"
    "fmt"
    "bufio"
)

func ApplyReplaceRule(content string, rule *ReplaceRule) string {
    if rule == nil || len(rule.Placeholders) == 0 {
        return content
    }

    hasCRLF := strings.Contains(content, "\r\n")
    normalized := strings.ReplaceAll(content, "\r\n", "\n")
    lines := strings.Split(normalized, "\n")

    targetIndices, err := ResolveTargetIndices(
        rule.Target, len(lines),
    )

    if err != nil {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sWarning: %s%v%s, %sskipping replace!\n",
            R, N, GG, err, DG, N,
        )
        return content
    }

    reader := bufio.NewReader(os.Stdin)
    values := make(map[string]string)

    for _, ph := range rule.Placeholders {
        found := false
        for _, idx := range targetIndices {
            if strings.Contains(lines[idx], ph) {
                found = true
                break
            }
        }

        if !found {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sWarning: placeholder %s%s %snot found in target %s%s%s\n",
                R, N, GG, ph, N, GG, rule.Target, N,
            )
            continue
        }

        val, alreadyAsked := values[ph]
        if !alreadyAsked {
            val = Prompt(reader, ph)
            values[ph] = val
        }

        for _, idx := range targetIndices {
            lines[idx] = strings.ReplaceAll(lines[idx], ph, val)
        }
    }

    result := strings.Join(lines, "\n")
    if hasCRLF {
        result = strings.ReplaceAll(result, "\n", "\r\n")
    }

    return result
}

// Copyright (c) 2026 Senzdetta