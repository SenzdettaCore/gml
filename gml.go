// https://github.com/SenzdettaCore/gml

package main

import (
    "fmt"
    "os"
    "strings"
    "github.com/SenzdettaCore/gml/imod"
)

func main() {
    opts, err := imod.ParseArgs(os.Args[1:])
    if err != nil {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sError: %s%v%s\n",
            imod.R, imod.N, imod.GG, err, imod.N,
        )

        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sTry: %sgml --help%s\n",
            imod.R, imod.N, imod.GG, imod.N,
        )

        os.Exit(1)
    }

    licensesData := imod.ParseConfigData(imod.LicenseFS)
    if opts.List {
        names := imod.SortedLicname(licensesData)
        fmt.Printf(
            "%sAvailable licenses:\n",
            imod.N,
        )

        for _, name := range names {
            fmt.Printf(
                "%s- %s%s%s\n",
                imod.DG, imod.GG, name, imod.N,
            )
        }

        return
    }

    if opts.LicenseName == "" {
        imod.PrintUsage(os.Stderr)
        os.Exit(1)
    }

    licenseKey := strings.ToLower(opts.LicenseName)
    info, exists := licensesData[licenseKey]

    if !exists {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sLicense: %s%s %snot found!\n",
            imod.R, imod.N, imod.GG, opts.LicenseName, imod.N,
        )

        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sTry: %sgml --list%s\n",
            imod.R, imod.N, imod.GG, imod.N,
        )

        os.Exit(1)
    }

    rawContent, err := imod.ResolveLicenseContent(info, opts.FromNet)
    if err != nil {
        fmt.Fprintf(
            os.Stderr,
            "%s[!] %sFailed to get license: %s%v%s\n",
            imod.R, imod.N, imod.GG, err, imod.N,
        )
        os.Exit(1)
    }

    finalContent := rawContent
    if !opts.NoReplace {
        finalContent = imod.ApplyReplaceRule(
            finalContent, info.Replace,
        )
    }

    if opts.OutputPath != "" {
        err = os.WriteFile(
            opts.OutputPath,
            []byte(finalContent),
            0644,
        )

        if err != nil {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sFailed to write: %s%s %s(%s%v%s)%s\n",
                imod.R, imod.N, imod.GG, opts.OutputPath, imod.DG,
                imod.CC, err, imod.DG, imod.N,
            )
            os.Exit(1)
        }

        fmt.Fprintf(
            os.Stderr,
            "%s[+] %sLicense: %s%s %ssaved to %s%s%s\n",
            imod.GG, imod.N, imod.GG, info.Name, imod.N,
            imod.GG, opts.OutputPath, imod.N,
        )

        return
    }

    fmt.Print(finalContent)
}

// Copyright (c) 2026 Senzdetta