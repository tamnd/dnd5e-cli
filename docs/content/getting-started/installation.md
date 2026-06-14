---
title: "Installation"
description: "Install dnd5e from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/dnd5e-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `dnd5e` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/dnd5e-cli/cmd/dnd5e@latest
```

That puts `dnd5e` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/dnd5e-cli
cd dnd5e-cli
make build        # produces ./bin/dnd5e
./bin/dnd5e version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/dnd5e:latest --help
```

## Checking the install

```bash
dnd5e version
```

prints the version and exits.
