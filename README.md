# GML
gml is a CLI tool for automating license retrieval and setting up copyright information in your project.

## Installation
```bash
# bash
GOBIN="${PREFIX:-/usr}/bin" go install -ldflags='-s -w' -trimpath github.com/SenzdettaCore/gml@latest

# for other shells, complete the command using bash -c '<command>'
bash -c 'GOBIN="${PREFIX:-/usr}/bin" go install -buildvsc=false -ldflags="-s -w" -trimpath github.com/SenzdettaCore/gml@latest'
```

## Usage
```bash
gml --list
gml --help

gml gpl-3.0

gml mit --noreplace
gml apache-2.0 --output LICENSE
gml npsl --fromnet

gml gpl-3.0 --fromnet --output gplv3.txt
gml bsd-2-clause --noreplace --fromnet --output LICENSR
```