# FOSSA Licensing Evidence

This document records the technical evidence for the FOSSA licensing findings reported on 30 December 2026. It is not legal advice and does not approve, ignore, or otherwise resolve any FOSSA issue.

## Reviewed FOSSA revision

- Project locator: `custom+40901/src`
- Revision: `dependency-update-2026-12-30`
- Dependency origins: both reviewed modules are discovered from `go.mod`.

This revision was analysed from a source export without Git metadata, so FOSSA filed it under the separate project `src` and not under WGA's project, `custom+40901/git@github.com:blackfyre/wga.git`. The issue IDs below belong to `src`. The file matches belong to the module versions and do not depend on the project.

| Issue ID | Module                       | FOSSA licence finding      | Matched files | Compiled for Linux/amd64 |
| -------- | ---------------------------- | -------------------------- | ------------- | ------------------------ |
| 24806295 | `modernc.org/libc@v1.80.1`   | LGPL-2.0-only              | 2             | 1                        |
| 24806298 | `modernc.org/libc@v1.80.1`   | GPL-2.0-or-later           | 5             | 0                        |
| 24806299 | `modernc.org/libc@v1.80.1`   | GPL-2.0-only               | 13            | 0                        |
| 24806303 | `modernc.org/libc@v1.80.1`   | GPL-3.0-with-GCC-exception | 97            | 1                        |
| 24806309 | `modernc.org/libc@v1.80.1`   | LGPL-2.1-only              | 12            | 1                        |
| 24806310 | `modernc.org/libc@v1.80.1`   | GPL-3.0-only               | 2             | 0                        |
| 24806311 | `modernc.org/libc@v1.80.1`   | LGPL-3.0-only              | 3             | 0                        |
| 24806314 | `modernc.org/libc@v1.80.1`   | LGPL-2.1-or-later          | 234           | 2                        |
| 24806317 | `modernc.org/libc@v1.80.1`   | GPL-3.0-or-later           | 2             | 0                        |
| 24806296 | `modernc.org/sqlite@v1.64.0` | CDDL-1.0                   | 1             | 0                        |
| 24806297 | `modernc.org/sqlite@v1.64.0` | GPL-2.0-or-later           | 1             | 0                        |
| 24806316 | `modernc.org/sqlite@v1.64.0` | MPL-2.0                    | 1             | 0                        |

FOSSA's authoritative match record is available to authorised reviewers through each issue URL or the revision dependency API with `includeMatches=true`. Request every page. Do not copy the API token into a command history or document.

```text
GET /api/v2/revisions/
  custom%2B40901%2Fsrc%24dependency-update-2026-12-30/
  dependencies?includeMatches=true&count=100&page=1
```

## Linux/amd64 build selection

WGA's release configuration builds a `linux/amd64` binary with `CGO_ENABLED=0`. The following command lists the packages in that build and the Go files selected for them:

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go list -deps -f '{{.ImportPath}}: {{join .GoFiles " "}}' ./cmd/wga \
  | grep '^modernc.org/'
```

It selects two of the files behind the findings:

| File                                                      | FOSSA licence findings for the file             |
| --------------------------------------------------------- | ----------------------------------------------- |
| `modernc.org/libc@v1.80.1/uuid/uuid/uuid_linux_amd64.go`  | GPL-3.0-with-GCC-exception, LGPL-2.1-or-later   |
| `modernc.org/libc@v1.80.1/sys/types/types_linux_amd64.go` | LGPL-2.0-only, LGPL-2.1-only, LGPL-2.1-or-later |

None of the three files behind the `modernc.org/sqlite` findings is compiled:

| File                                                          | Finding          | Why it is not compiled                                                                                     |
| ------------------------------------------------------------- | ---------------- | ---------------------------------------------------------------------------------------------------------- |
| `modernc.org/sqlite@v1.64.0/lib/sqlite_illumos_amd64.go`      | CDDL-1.0         | Built only for illumos                                                                                     |
| `modernc.org/sqlite@v1.64.0/lib/sqlite_g_00000000000c0000.go` | GPL-2.0-or-later | Built only for Windows                                                                                     |
| `modernc.org/sqlite@v1.64.0/LICENSE-3RD-PARTY.md`             | MPL-2.0          | Notice text for `github.com/hashicorp/golang-lru/v2`, which the notice lists as not compiled into anything |

The other matched files in `modernc.org/libc` belong to packages and platform variants that WGA's Linux/amd64 build does not select. Their presence does not negate the compiled matches above.

The previous revision, `dependency-update-2026-08-29` of WGA's project, reviewed `modernc.org/libc@v1.75.6` and `modernc.org/sqlite@v1.57.0`. It reported the same nine licence findings for `modernc.org/libc` and the same findings for the two compiled files. For `modernc.org/sqlite` it reported only GPL-3.0-or-later, in a file that version 1.64.0 no longer contains.

The reviewed module source identifies `modernc.org/libc` and `modernc.org/sqlite` as BSD-3-Clause at their top-level `LICENSE` files. Both modules also include third-party notices. Those records are evidence about upstream licensing, not a conclusion about the obligations of the compiled generated files.

## Deployment targets

| Target              | Evidence                                                                                                                   | Status                                |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- |
| Release archive     | `.goreleaser.yaml` sets `linux`, `amd64`, and `CGO_ENABLED=0`.                                                             | Reviewed                              |
| Railway UAT service | The service deploys `blackfyre/wga` from `main` with Railpack. Railway configuration does not expose its CPU architecture. | Architecture confirmation outstanding |

No FOSSA issue exception, policy approval, licence correction, or credentialed CI policy gate may rely on this document until a legal review covers the compiled files and every shipped target.

## Dependency upgrades

When either reviewed `modernc` module changes version, repeat the FOSSA-match retrieval and build-selection review. Do not treat this evidence as applying to the new version.
