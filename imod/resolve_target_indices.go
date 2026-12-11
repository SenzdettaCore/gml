// https://github.com/SenzdettaCore/gml

package imod

import (
    "fmt"
    "strings"
    "strconv"
)

func ResolveTargetIndices(
    target string,
    totalLines int,
) ([]int, error) {
    if totalLines <= 0 {
        return nil, fmt.Errorf(
            "license content is empty",
        )
    }

    if target == "all" {
        indices := make([]int, totalLines)
        for i := 0; i < totalLines; i++ {
            indices[i] = i
        }
        return indices, nil
    }

    if !strings.HasPrefix(target, "l") {
        return nil, fmt.Errorf(
            "target %s is not recognized",
            target,
        )
    }

    spec := strings.TrimPrefix(target, "l")
    if strings.Contains(spec, "-") {
        bounds := strings.Split(spec, "-")
        if len(bounds) != 2 {
            return nil, fmt.Errorf(
                "range format %s is invalid",
                target,
            )
        }

        startLine, err1 := strconv.Atoi(
            strings.TrimSpace(bounds[0]),
        )

        endLine, err2 := strconv.Atoi(
            strings.TrimSpace(bounds[1]),
        )

        if (err1 != nil ||
            err2 != nil ||
            startLine < 1 ||
            endLine < 1) {
                return nil, fmt.Errorf(
                    "line range %s is invalid",
                    target,
                )
        }

        if startLine > endLine {
            return nil, fmt.Errorf(
                "line range %s is inverted (start > end)",
                target,
            )
        }

        if startLine > totalLines {
            return nil, fmt.Errorf(
                "license has only %d lines, target start %s is out of bounds",
                totalLines, target,
            )
        }

        if endLine > totalLines {
            endLine = totalLines
        }

        var indices []int
        for lineNum := startLine; lineNum <= endLine; lineNum++ {
            indices = append(indices, lineNum-1)
        }

        return indices, nil
    }

    lineNum, err := strconv.Atoi(strings.TrimSpace(spec))
    if err != nil || lineNum < 1 {
        return nil, fmt.Errorf(
            "target line %s is invalid",
            target,
        )
    }

    if lineNum > totalLines {
        return nil, fmt.Errorf(
            "license has only %d lines, target %s not found",
            totalLines, target,
        )
    }

    return []int{lineNum - 1}, nil
}

// Copyright (c) 2026 Senzdetta