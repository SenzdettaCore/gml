// https://github.com/SenzdettaCore/gml

package imod

import (
    "os"
    "fmt"
    "strings"
)

func ParseArgs(args []string) (CLIOptions, error) {
    var opts CLIOptions

    for i := 0; i < len(args); i++ {
        arg := args[i]
        switch {
            case arg == "--help":
                PrintUsage(os.Stdout)
                os.Exit(0)
            case arg == "--list":
                opts.List = true
            case arg == "--noreplace":
                opts.NoReplace = true
            case arg == "--fromnet":
                opts.FromNet = true
            case arg == "--output":
                if i+1 >= len(args) {
                    return opts, fmt.Errorf(
                        "--output need file output",
                    )
                }
                i++
                opts.OutputPath = args[i]
            case strings.HasPrefix(arg, "-"):
                return opts, fmt.Errorf(
                    "invalid option %s",
                    arg,
                )
            default:
                if opts.LicenseName != "" {
                    return opts, fmt.Errorf(
                        "extra args %s",
                        arg,
                    )
                }
                opts.LicenseName = arg
        }
    }

    return opts, nil
}

// Copyright (c) 2026 Senzdetta