// https://github.com/SenzdettaCore/gml

package imod

import (
    "time"
    "strings"
    "fmt"
    "os"
    "io"
    "bufio"
    "strconv"
)

func Prompt(
    reader *bufio.Reader,
    placeholder string,
) string {
    defaultYear := strconv.Itoa(time.Now().Year())
    isYear := IsYearPLC(placeholder)

    for {
        if isYear {
            fmt.Fprintf(
                os.Stdin,
                "%s[*] %sreplace: %s%s %s(%sdefault: %s%s%s) ->%s ",
                B, N, GG, placeholder, DG,
                N, GG, defaultYear, DG,
                N,
            )
        } else {
            fmt.Fprintf(
                os.Stdin,
                "%s[*] %sreplace: %s%s %s->%s ",
                B, N, GG, placeholder, DG, N,
            )
        }

        input, err := reader.ReadString('\n')
        if err != nil && err != io.EOF {
            return ""
        }

        val := strings.TrimSpace(input)
        if isYear {
            if val == "" {
                return defaultYear
            }
            return val
        }

        if val == "" {
            fmt.Fprintf(
                os.Stderr,
                "%s[!] %sValue: %s%s %scannot be empty!\n",
                R, N, GG, placeholder, N,
            )

            if err == io.EOF {
                return ""
            }

            continue
        }

        return val
    }
}

// Copyright (c) 2026 Senzdetta