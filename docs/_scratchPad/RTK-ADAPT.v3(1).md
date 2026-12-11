# RTK Adaptation for Codex

Local reliability-first RTK rules for Codex on this machine.

## Environment

Codex is normally started from Git Bash / MSYS2 on Windows.

Treat repository work as Git-Bash/POSIX shell work, not PowerShell and not Windows `cmd.exe`.

## Main Principle

Correctness and task completion are more important than RTK token savings.

Use RTK where it is reliable and helpful. Do not force RTK when it makes Codex less capable, less accurate, or slower to complete the task.

## Preferred RTK Use

Prefer RTK for commands where it works reliably:

```bash
rtk git status
rtk git diff --name-only
rtk git diff -- <path>
rtk git log --oneline -20
rtk gh issue view <number> --json number,title,state,body,url,labels,comments
rtk gh pr view <number> --json number,title,state,body,url,labels,comments,files
rtk go test ./...
rtk cargo test
rtk npm test
rtk npm run build
```

## Search and Reading

Prefer narrow searches before reading large files:

```bash
rg -n -C 3 "pattern" <path>
rg --files
```

RTK may be used for search, but it is not mandatory:

```bash
rtk rg -n -C 3 "pattern" <path>
rtk rg --files
```

Avoid full-file dumps when a narrow search or bounded read is enough.

If using `rtk read`, prefer bounded reads for medium or large files:

```bash
rtk read --max-lines 160 <file>
rtk read --tail-lines 120 <file>
```

For small files, normal file reading is acceptable.

## Avoid During Normal Repo Work

Avoid PowerShell cmdlets:

```powershell
Get-Content
Get-ChildItem
Select-String
```

Avoid Windows `cmd.exe` fallbacks:

```cmd
cmd /c type
cmd /c dir
```

Prefer Git-Bash/POSIX tools or reliable RTK-wrapped equivalents.

## Fallback Rule

If RTK causes command failures, bad path handling, repeated fallbacks, unreadable output, MSYS/Git-Bash runtime errors, or excessive output, stop forcing RTK for that operation and use the normal reliable tool.

Do not spend effort optimizing RTK savings unless the user explicitly asks for that.

## GitHub Access

Use `rtk gh ...` when GitHub context is needed and network access is available.

If GitHub access is blocked by Codex approval, sandboxing, firewall, or network policy, report that directly and continue with local context where reasonable.

## Generated RTK File

Keep `RTK.md` as the generated/upstream RTK file.

Keep local overrides in this file.
