// https://github.com/SenzdettaCore/gml

package imod

import (
    "bufio"
    "strings"
)

func ParseConfigData(content string) map[string]LicenseInfo {
    licenses := make(map[string]LicenseInfo)
    var currentLicense string

    scanner := bufio.NewScanner(strings.NewReader(content))
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        if strings.HasPrefix(
            line, "[License:",
        ) && strings.HasSuffix(line, "]") {
            rawName := line[9 : len(line)-1]
            currentLicense = CleanToken(rawName)
            continue
        }

        if currentLicense == "" {
            continue
        }

        key := strings.ToLower(currentLicense)
        info, exists := licenses[key]
        if !exists {
            info = LicenseInfo{
                Name: currentLicense,
            }
        }

        if strings.HasPrefix(line, "download:") {
            parts := strings.SplitN(line, ":", 2)
            if len(parts) == 2 {
                info.Download = CleanToken(parts[1])
                licenses[key] = info
            }
            continue
        }

        if strings.HasPrefix(line, "replace:") {
            parts := strings.SplitN(line, ":", 2)
            if len(parts) == 2 {
                info.Replace = ParseReplaceRule(parts[1])
                licenses[key] = info
            }
            continue
        }
    }

    return licenses
}

// Copyright (c) 2026 Senzdetta