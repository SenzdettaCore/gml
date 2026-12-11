// https://github.com/SenzdettaCore/gml

package imod

import (
    "sort"
)

func SortedLicname(
    licensesData map[string]LicenseInfo,
) []string {
    var names []string

    for _, v := range licensesData {
        names = append(names, v.Name)
    }

    sort.Strings(names)
    return names
}

// Copyright (c) 2026 Senzdetta