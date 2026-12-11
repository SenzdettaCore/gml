// https://github.com/SenzdettaCore/gml

package imod

func ResolveLicenseContent(
    info LicenseInfo, fromNet bool,
) (string, error) {
    if fromNet {
        return FetchFromNetwork(
            info.Download,
        )
    }

    content, err := LoadEmbeddedLicense(info.Name)
    if err == nil {
        return content, nil
    }

    if info.Download != "" {
        return FetchFromNetwork(info.Download)
    }

    return "", err
}

// Copyright (c) 2026 Senzdetta