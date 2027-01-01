# Code signing policy

**Status:** The project has applied for free code signing with the SignPath Foundation. Until the first signed release is announced in the [Changelog](CHANGELOG.md) and in issue [#805](https://github.com/rokath/trice/issues/805), the Windows binaries are unsigned.

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org)

## What is signed

File                    | Platforms
----------------------- | ----------------------------------------------
`trice.exe`, `tlog.exe` | Windows amd64, arm64 and 386 release archives

Only these executables are signed. They are built from the tagged source of this repository by the [release workflow](.github/workflows/goreleaser.yml) with [GoReleaser](.goreleaser.yaml) on GitHub Actions. Every signing request is approved manually. No third-party binaries are signed.

## Team roles

Role                     | Members
------------------------ | ----------------------------------------------
Committers and reviewers | [Thomas Höhenleitner (@rokath)](https://github.com/rokath)
Approvers                | [Thomas Höhenleitner (@rokath)](https://github.com/rokath)

Committers change the source without additional review. Every pull request from other contributors is reviewed by a committer before it is merged. All team members use multi-factor authentication for GitHub and SignPath.

## Privacy policy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

`trice` and `tlog` open network connections only when you select a network option, for example TCP or UDP input or the display server.
