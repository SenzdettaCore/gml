// https://github.com/SenzdettaCore/gml

package imod

import (
    "fmt"
    "os"
    "io"
)

func PrintUsage(fdout io.Writer) {
    if fdout == nil {
        fdout = os.Stdout
    }

    fmt.Fprintf(
        fdout,
        "%s[ %sgml %s%s %sby %sSenzdetta %s]%s\n",
        DG, N, GG, Version, N, GG, DG, N,
    )

    fmt.Fprintln(fdout)

    fmt.Fprintf(
        fdout,
        "%sUsage:\n",
        N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %s<license> [--output <file>] [--noreplace] [--fromnet]%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %s--list%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %s--help%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintln(fdout)

    fmt.Fprintf(
        fdout,
        "%sExample:\n",
        N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %smit%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %sbsd-2-clause --fromnet%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %sapache-2.0 --noreplace%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %sgpl-3.0 --noreplace --output LICENSE%s\n",
        DG, GG, CC, N,
    )

    fmt.Fprintf(
        fdout,
        "%s* %sgml %s--list%s\n",
        DG, GG, CC, N,
    )
}

// Copyright (c) 2026 Senzdetta