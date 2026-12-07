# CLI 完整参数参考

[首页](index.html) · [按场景查命令](commands.md)

由当前二进制的 `--help` 导出，包含所有可发现的子命令与参数；不执行登录、Docker 或业务操作。用法解释和风险说明以 [命令手册](commands.md) 为入口。升级后应重新导出并核对差异。

## sbx

```text
Run Claude Code / Codex tasks in container sandboxes

Usage:
  sbx [command]

Available Commands:
  admit       Check v2 task policy and runtime admission without provisioning
  attach      Enter the task's agent session (tmux; Ctrl-b, release, then d leaves it running)
  clean       Reclaim disk: old images and derived caches (--deep also clears package and build caches)
  completion  Generate the autocompletion script for the specified shell
  config      Inspect the effective configuration, or write a template for it
  doctor      Check docker, the proxy, login, trust and the agent's first-run state
  done        Finish a task: remove its container, network, dep volumes, worktree and state; keep the branch
  drop        Finish a task and delete its branch too (asks you to type the task name)
  events      Inspect or flush the private durable team-event outbox
  execution   Inspect durable execution progress
  forward     Single-target TCP holes from a task to one address you name
  help        Help about any command
  isolation   Inspect or adopt this user's dedicated Docker daemon
  login       Log in to an agent inside the sandbox (uses default_agent; credentials live in sbx-home, shared by every task)
  logs        Show a headless run's output (sbx run -p); -f follows it
  ls          List the tasks in this workspace (--all for every workspace)
  memory      Manage reviewed project memory and Claude host/sandbox synchronization
  net         Inspect and adjust what tasks can reach on the network
  path        Print a task's working directory (omit task for main, the repo root): cd $(sbx path <task>)
  policy      Inspect the fixed administrator policy and effective ceilings
  port        Expose a port from the task on 127.0.0.1 (--rm takes it back)
  prep        Freeze private dependencies into an image that new tasks start from
  run         Create or resume a task and start the agent in its sandbox (omit task for main)
  schema      List or export bundled JSON Schemas without configuration or Docker
  shell       Open a bash shell in the task's container
  stop        Stop the task's container, keeping everything; stops sbx-proxy with the last task
  task        Run and inspect general tasks with registered inputs and delivery targets
  trust       Review what this repo's .sbx/ contains and record it as trusted
  upgrade     Upgrade claude in the sandbox to the latest version (rebuilds the agent layer; new tasks pick it up)
  version     Print application and protocol version information

Flags:
  -h, --help      help for sbx
  -v, --verbose   print every docker and git command sbx runs
      --version   version for sbx

Use "sbx [command] --help" for more information about a command.
```

## sbx admit

```text
Check v2 task policy and runtime admission without provisioning

Usage:
  sbx admit --spec <file|-> [flags]

Flags:
      --envelope string   alias for --spec; accepts v2 tasks only
  -h, --help              help for admit
      --spec string       v2 task file or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx attach

```text
Enter the task's agent session (tmux; Ctrl-b, release, then d leaves it running)

Usage:
  sbx attach <task> [flags]

Flags:
  -h, --help   help for attach

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx clean

```text
Reclaim disk: old images and derived caches (--deep also clears package and build caches)

Usage:
  sbx clean [flags]

Flags:
      --deep   also clear package caches and the BuildKit build cache (they have to be re-fetched)
  -h, --help   help for clean
  -y, --yes    skip the confirmation (for scripts)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx completion

```text
Generate the autocompletion script for sbx for the specified shell.
See each sub-command's help for details on how to use the generated script.

Usage:
  sbx completion [command]

Available Commands:
  bash        Generate the autocompletion script for bash
  fish        Generate the autocompletion script for fish
  powershell  Generate the autocompletion script for powershell
  zsh         Generate the autocompletion script for zsh

Flags:
  -h, --help   help for completion

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx completion [command] --help" for more information about a command.
```

## sbx completion bash

```text
Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(sbx completion bash)

To load completions for every new session, execute once:

#### Linux:

	sbx completion bash > /etc/bash_completion.d/sbx

#### macOS:

	sbx completion bash > $(brew --prefix)/etc/bash_completion.d/sbx

You will need to start a new shell for this setup to take effect.

Usage:
  sbx completion bash

Flags:
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx completion fish

```text
Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	sbx completion fish | source

To load completions for every new session, execute once:

	sbx completion fish > ~/.config/fish/completions/sbx.fish

You will need to start a new shell for this setup to take effect.

Usage:
  sbx completion fish [flags]

Flags:
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx completion powershell

```text
Generate the autocompletion script for powershell.

To load completions in your current shell session:

	sbx completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

Usage:
  sbx completion powershell [flags]

Flags:
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx completion zsh

```text
Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(sbx completion zsh)

To load completions for every new session, execute once:

#### Linux:

	sbx completion zsh > "${fpath[1]}/_sbx"

#### macOS:

	sbx completion zsh > $(brew --prefix)/share/zsh/site-functions/_sbx

You will need to start a new shell for this setup to take effect.

Usage:
  sbx completion zsh [flags]

Flags:
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx config

```text
Inspect the effective configuration, or write a template for it

Usage:
  sbx config [command]

Available Commands:
  init        Write a commented <repo>/.sbx/sandbox.toml template (the project layer)
  show        Print every effective value and which layer it came from

Flags:
  -h, --help   help for config

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx config [command] --help" for more information about a command.
```

## sbx config init

```text
Write a commented <repo>/.sbx/sandbox.toml template (the project layer)

Usage:
  sbx config init [flags]

Flags:
      --force         overwrite an existing file
  -h, --help          help for init
      --lang string   comment language of the template: en | zh (default "en")
      --print         print the template instead of writing it

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx config show

```text
Print every effective value and which layer it came from

Usage:
  sbx config show [flags]

Flags:
  -h, --help   help for show

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx doctor

```text
Check docker, the proxy, login, trust and the agent's first-run state

Usage:
  sbx doctor [flags]

Flags:
  -h, --help     help for doctor
      --quick    skip the slow checks (the first-run smoke test)
      --strict   exit non-zero on warnings too (for scripts)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx done

```text
Finish a task: remove its container, network, dep volumes, worktree and state; keep the branch

Usage:
  sbx done <task>... [flags]

Flags:
      --force   remove the task even with uncommitted changes in its worktree
  -h, --help    help for done

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx drop

```text
Finish a task and delete its branch too (asks you to type the task name)

Usage:
  sbx drop <task> [flags]

Flags:
      --force   drop it even with uncommitted changes in its worktree
  -h, --help    help for drop
  -y, --yes     skip the confirmation (for scripts)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx events

```text
Inspect or flush the private durable team-event outbox

Usage:
  sbx events [command]

Available Commands:
  flush       
  status      

Flags:
  -h, --help   help for events

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx events [command] --help" for more information about a command.
```

## sbx events flush

```text
Usage:
  sbx events flush [flags]

Flags:
  -h, --help   help for flush

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx events status

```text
Usage:
  sbx events status [flags]

Flags:
  -h, --help   help for status

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx execution

```text
Inspect durable execution progress

Usage:
  sbx execution [command]

Available Commands:
  status      Read recorded attempts without contacting Docker

Flags:
  -h, --help   help for execution

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx execution [command] --help" for more information about a command.
```

## sbx execution status

```text
Read recorded attempts without contacting Docker

Usage:
  sbx execution status <task> [flags]

Flags:
  -h, --help   help for status
      --json   print versioned execution status JSON

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx forward

```text
A forward lets a task reach exactly one address and port -- a database on your machine,
or one on an internal network. The task still has no default route and still reaches the
internet only through the proxy. Because a forward names a real address, it can only be
written on your own machine: the project layer rejects it.

Usage:
  sbx forward [command]

Available Commands:
  init        Write a commented [[forward]] template into the workspace layer

Flags:
  -h, --help   help for forward

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx forward [command] --help" for more information about a command.
```

## sbx forward init

```text
Write a commented [[forward]] template into the workspace layer

Usage:
  sbx forward init [flags]

Flags:
      --force         overwrite an existing file
  -h, --help          help for init
      --lang string   comment language of the template: en | zh (default "en")
      --print         print the template instead of writing it

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx isolation

```text
Inspect or adopt this user's dedicated Docker daemon

Usage:
  sbx isolation [command]

Available Commands:
  adopt       Explicitly bind existing volumes to this user's dedicated daemon; preserve credentials
  status      Read-only daemon ownership and legacy-volume status

Flags:
  -h, --help   help for isolation

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx isolation [command] --help" for more information about a command.
```

## sbx isolation adopt

```text
Explicitly bind existing volumes to this user's dedicated daemon; preserve credentials

Usage:
  sbx isolation adopt [flags]

Flags:
  -h, --help   help for adopt

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx isolation status

```text
Read-only daemon ownership and legacy-volume status

Usage:
  sbx isolation status [flags]

Flags:
  -h, --help   help for status
      --json   print non-secret ownership metadata as JSON

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx login

```text
Log in to an agent inside the sandbox (uses default_agent; credentials live in sbx-home, shared by every task)

Usage:
  sbx login [claude|codex] [flags]

Flags:
      --console         claude: use an Anthropic Console account (usage billing) instead of a Claude subscription
      --email string    claude: pre-fill this email address on the login page
      --force           run the login flow again, or replace existing credentials when importing
  -h, --help            help for login
      --import string   codex: import credentials from a local Codex directory or auth.json (use --force to replace existing credentials)
      --logout          log out, clearing the credentials in sbx-home
      --status          only print who is logged in, do not log in

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx logs

```text
Show a headless run's output (sbx run -p); -f follows it

Usage:
  sbx logs <task> [flags]

Flags:
  -f, --follow     keep printing new output until the task finishes
  -h, --help       help for logs
  -n, --tail int   only show the last n lines (default: everything, or 20 with -f)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx ls

```text
List the tasks in this workspace (--all for every workspace)

Usage:
  sbx ls [flags]

Flags:
      --all         list tasks in every workspace, not just this repo's
  -h, --help        help for ls
      --no-denied   skip the DENIED column (it reads the proxy's access log)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory

```text
Manage reviewed project memory and Claude host/sandbox synchronization

Usage:
  sbx memory [command]

Available Commands:
  add         Submit a manual experience candidate (never automatically approved)
  approve     Record an explicit review bound to the displayed entry digest
  archive     Record an explicit review bound to the displayed entry digest
  candidates  Read project memory entries as JSON
  check       Validate authoritative history and derive current views without a separate index (JSON)
  draft       Create and review source-bound rule/skill drafts; never installs or publishes
  edit        Correct an automatically captured project memory
  export      Print a portable bundle of explicitly selected approved experience (JSON)
  extract     Freeze safe task material and call a tool-free model to propose candidates (may incur API charges)
  feedback    Record or inspect explicit operator feedback; never changes approval
  findings    Inspect or acknowledge review issues without changing approval
  forget      Stop using an automatically captured project memory
  handoff     Rebuild a task handoff from durable facts without running the task (JSON)
  import      Map a portable bundle to a local project as unapproved candidates
  inspect     Report duplicate/conflict hints, review expiry and storage usage (JSON)
  job         Inspect a frozen extraction job (JSON)
  jobs        List locally persisted extraction jobs without Docker (JSON)
  list        Read project memory entries as JSON
  processing  Inspect automatic memory post-processing independently of business status (JSON)
  project     Register and bind local project knowledge
  pull        Bring memory written in the sandbox back to the host (shows the diff, then asks)
  recover     Mark an abandoned extraction interrupted without a model call
  reject      Record an explicit review bound to the displayed entry digest
  renew       Record an explicit review bound to the displayed entry digest
  retry       Retry extraction using frozen material; may incur another API charge
  search      Explain memory relevance and applicability without pinning a snapshot (JSON)
  show        Read project memory entries as JSON
  snapshot    Freeze approved project knowledge and print a reusable snapshot (JSON)
  stats       Print project memory occupancy and current status counts (JSON)
  status      Read the recorded memory mode and snapshot without Docker (JSON)

Flags:
  -h, --help   help for memory

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx memory [command] --help" for more information about a command.
```

## sbx memory add

```text
Submit a manual experience candidate (never automatically approved)

Usage:
  sbx memory add [flags]

Flags:
      --file string      JSON with kind/title/content/source and optional paths/tags/supersedes
  -h, --help             help for add
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory approve

```text
Record an explicit review bound to the displayed entry digest

Usage:
  sbx memory approve <entry> [flags]

Flags:
      --digest string       current entry digest from show/candidates
  -h, --help                help for approve
      --project string      registered project
      --reason string       review explanation
      --review-due string   future RFC3339 expiry for approval/renewal
      --reviewer string     personal review declaration; organization identity comes from the host UID
      --sequence uint       expected project sequence (required for organization reviews)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory archive

```text
Record an explicit review bound to the displayed entry digest

Usage:
  sbx memory archive <entry> [flags]

Flags:
      --digest string       current entry digest from show/candidates
  -h, --help                help for archive
      --project string      registered project
      --reason string       review explanation
      --review-due string   future RFC3339 expiry for approval/renewal
      --reviewer string     personal review declaration; organization identity comes from the host UID
      --sequence uint       expected project sequence (required for organization reviews)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory candidates

```text
Read project memory entries as JSON

Usage:
  sbx memory candidates [flags]

Flags:
  -h, --help             help for candidates
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory check

```text
Validate authoritative history and derive current views without a separate index (JSON)

Usage:
  sbx memory check [flags]

Flags:
  -h, --help             help for check
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory draft

```text
Create and review source-bound rule/skill drafts; never installs or publishes

Usage:
  sbx memory draft [command]

Available Commands:
  create      Freeze explicit approved sources and write a rule/skill draft
  relations   Find drafts affected by a source entry; recheck source validity
  review      Record explicit draft review bound to its digest and validation declarations
  show        Inspect draft identity, current source validity and optional output files
  write       Recover writing an existing frozen draft without regeneration

Flags:
  -h, --help   help for draft

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx memory draft [command] --help" for more information about a command.
```

## sbx memory draft create

```text
Freeze explicit approved sources and write a rule/skill draft

Usage:
  sbx memory draft create [flags]

Flags:
      --file string      draft request JSON, explicit exact source refs and plan
  -h, --help             help for create
      --output string    relative draft directory; cannot target active skills/instructions
      --project string   registered authorized project
      --repo string      repository root for the explicit draft directory (default ".")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory draft relations

```text
Find drafts affected by a source entry; recheck source validity

Usage:
  sbx memory draft relations [flags]

Flags:
      --entry string     optional source entry ID (default: all drafts)
  -h, --help             help for relations
      --project string   registered authorized project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory draft review

```text
Record explicit draft review bound to its digest and validation declarations

Usage:
  sbx memory draft review <draft> [flags]

Flags:
      --decision string     approved|rejected (never publishes)
      --digest string       current draft record digest
  -h, --help                help for review
      --output string       relative draft directory; cannot target active skills/instructions
      --project string      registered authorized project
      --reason string       explicit review explanation
      --repo string         repository root for the explicit draft directory (default ".")
      --reviewer string     personal declaration; managed identity comes from host UID (default "operator")
      --validation string   JSON array of scenario/outcome/evidence declarations; required for approval

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory draft show

```text
Inspect draft identity, current source validity and optional output files

Usage:
  sbx memory draft show <draft> [flags]

Flags:
  -h, --help             help for show
      --output string    relative draft directory; cannot target active skills/instructions
      --project string   registered authorized project
      --repo string      repository root for the explicit draft directory (default ".")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory draft write

```text
Recover writing an existing frozen draft without regeneration

Usage:
  sbx memory draft write <draft> [flags]

Flags:
  -h, --help             help for write
      --output string    relative draft directory; cannot target active skills/instructions
      --project string   registered authorized project
      --repo string      repository root for the explicit draft directory (default ".")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory edit

```text
Correct an automatically captured project memory

Usage:
  sbx memory edit <entry> [flags]

Flags:
      --content string   corrected memory text, including any limits
  -h, --help             help for edit
      --paths strings    replace relative path patterns; use an empty value for project-wide memory
      --project string   registered project
      --title string     replacement title

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory export

```text
Print a portable bundle of explicitly selected approved experience (JSON)

Usage:
  sbx memory export [flags]

Flags:
      --entries strings   explicit approved entry IDs, comma-separated (1-20)
  -h, --help              help for export
      --project string    source local project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory extract

```text
Freeze safe task material and call a tool-free model to propose candidates (may incur API charges)

Usage:
  sbx memory extract <task> [flags]

Flags:
      --attempt string   attempt ID (default: latest)
  -h, --help             help for extract
      --project string   target local project (required for general tasks)
      --scope string     task namespace: git or general (default "git")
      --summary string   explicitly authorized, scrubbed summary JSON (max 16 KiB)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory feedback

```text
Record or inspect explicit operator feedback; never changes approval

Usage:
  sbx memory feedback [command]

Available Commands:
  add         Record a personal assertion bound to an exact entry digest (not verification)
  list        List digest-bound feedback assertions (JSON)

Flags:
  -h, --help   help for feedback

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx memory feedback [command] --help" for more information about a command.
```

## sbx memory feedback add

```text
Record a personal assertion bound to an exact entry digest (not verification)

Usage:
  sbx memory feedback add <entry> [flags]

Flags:
      --actor string     personal declaration; managed identity comes from host UID (default "operator")
      --digest string    exact displayed entry revision digest
  -h, --help             help for add
      --kind string      retrieved|injected|helpful|validated|counterexample (operator assertion)
      --note string      bounded safe explanation, no raw logs or credentials
      --project string   registered project
      --task string      optional task reference (operator declaration)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory feedback list

```text
List digest-bound feedback assertions (JSON)

Usage:
  sbx memory feedback list [flags]

Flags:
  -h, --help             help for list
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory findings

```text
Inspect or acknowledge review issues without changing approval

Usage:
  sbx memory findings [command]

Available Commands:
  list        List current evidence, expiry, condition and counterexample review issues
  review      Record explicit handling of a current finding without changing approval

Flags:
  -h, --help   help for findings

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx memory findings [command] --help" for more information about a command.
```

## sbx memory findings list

```text
List current evidence, expiry, condition and counterexample review issues

Usage:
  sbx memory findings list [flags]

Flags:
      --facts stringToString   trusted equality facts for the current review view (default [])
  -h, --help                   help for list
      --project string         registered authorized project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory findings review

```text
Record explicit handling of a current finding without changing approval

Usage:
  sbx memory findings review [flags]

Flags:
      --decision string        acknowledged|needs_update|dismissed
      --facts stringToString   trusted equality facts for the current review view (default [])
      --finding string         current finding ID
  -h, --help                   help for review
      --project string         registered authorized project
      --reason string          explicit finding review explanation
      --reviewer string        personal declaration; managed identity comes from host UID (default "operator")
      --sequence uint          expected project sequence; required in organization mode

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory forget

```text
Stop using an automatically captured project memory

Usage:
  sbx memory forget <entry> [flags]

Flags:
  -h, --help             help for forget
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory handoff

```text
Rebuild a task handoff from durable facts without running the task (JSON)

Usage:
  sbx memory handoff <task> [flags]

Flags:
      --attempt string   attempt ID (default: latest)
  -h, --help             help for handoff
      --scope string     task namespace: git or general (default "git")
      --summary string   attach operator-authored safe goal/progress/next steps JSON

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory import

```text
Map a portable bundle to a local project as unapproved candidates

Usage:
  sbx memory import [flags]

Flags:
      --file string      reviewed portable bundle JSON, max 256 KiB
  -h, --help             help for import
      --project string   explicit destination local project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory inspect

```text
Report duplicate/conflict hints, review expiry and storage usage (JSON)

Usage:
  sbx memory inspect [flags]

Flags:
  -h, --help             help for inspect
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory job

```text
Inspect a frozen extraction job (JSON)

Usage:
  sbx memory job <job> [flags]

Flags:
  -h, --help   help for job

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory jobs

```text
List locally persisted extraction jobs without Docker (JSON)

Usage:
  sbx memory jobs [flags]

Flags:
  -h, --help   help for jobs

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory list

```text
Read project memory entries as JSON

Usage:
  sbx memory list [flags]

Flags:
  -h, --help             help for list
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory processing

```text
Inspect automatic memory post-processing independently of business status (JSON)

Usage:
  sbx memory processing <task> [flags]

Flags:
      --attempt string   attempt ID (default: latest)
  -h, --help             help for processing
      --scope string     task namespace: git or general (default "git")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory project

```text
Register and bind local project knowledge

Usage:
  sbx memory project [command]

Available Commands:
  bind        Bind a Git repository and all its worktrees to one project
  create      Create an empty local project memory store
  show        Print project metadata and immutable review history as JSON

Flags:
  -h, --help   help for project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx memory project [command] --help" for more information about a command.
```

## sbx memory project bind

```text
Bind a Git repository and all its worktrees to one project

Usage:
  sbx memory project bind [flags]

Flags:
  -h, --help             help for bind
      --project string   registered project
      --repo string      Git repository or worktree directory (default ".")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory project create

```text
Create an empty local project memory store

Usage:
  sbx memory project create <project> [flags]

Flags:
  -h, --help   help for create

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory project show

```text
Print project metadata and immutable review history as JSON

Usage:
  sbx memory project show <project> [flags]

Flags:
  -h, --help   help for show

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory pull

```text
Bring memory written in the sandbox back to the host (shows the diff, then asks)

Usage:
  sbx memory pull [flags]

Flags:
  -h, --help   help for pull
  -y, --yes    write without asking

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory recover

```text
Mark an abandoned extraction interrupted without a model call

Usage:
  sbx memory recover <job> [flags]

Flags:
  -h, --help   help for recover

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory reject

```text
Record an explicit review bound to the displayed entry digest

Usage:
  sbx memory reject <entry> [flags]

Flags:
      --digest string       current entry digest from show/candidates
  -h, --help                help for reject
      --project string      registered project
      --reason string       review explanation
      --review-due string   future RFC3339 expiry for approval/renewal
      --reviewer string     personal review declaration; organization identity comes from the host UID
      --sequence uint       expected project sequence (required for organization reviews)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory renew

```text
Record an explicit review bound to the displayed entry digest

Usage:
  sbx memory renew <entry> [flags]

Flags:
      --digest string       current entry digest from show/candidates
  -h, --help                help for renew
      --project string      registered project
      --reason string       review explanation
      --review-due string   future RFC3339 expiry for approval/renewal
      --reviewer string     personal review declaration; organization identity comes from the host UID
      --sequence uint       expected project sequence (required for organization reviews)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory retry

```text
Retry extraction using frozen material; may incur another API charge

Usage:
  sbx memory retry <job> [flags]

Flags:
  -h, --help   help for retry

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory search

```text
Explain memory relevance and applicability without pinning a snapshot (JSON)

Usage:
  sbx memory search [flags]

Flags:
      --automatic              include automatically captured experience
      --facts stringToString   operator-observed equality facts, key=value; never credentials (default [])
  -h, --help                   help for search
      --limit int              entry budget, 1-20 (zero uses 20)
      --max-bytes int          context byte budget, 256-16384 (zero uses 16384)
      --paths strings          relative affected paths
      --project string         registered authorized project
      --query string           lexical query (max 2048 bytes / 64 terms); empty explains applicability
      --repo string            input root for watch files (default ".")
      --tags strings           matching tags
      --watch strings          explicit relative files to hash within repo

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory show

```text
Read project memory entries as JSON

Usage:
  sbx memory show <entry> [flags]

Flags:
  -h, --help             help for show
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory snapshot

```text
Freeze approved project knowledge and print a reusable snapshot (JSON)

Usage:
  sbx memory snapshot [flags]

Flags:
      --facts stringToString   operator-observed equality facts, key=value; never credentials (default [])
  -h, --help                   help for snapshot
      --limit int              entry budget, 1-20 (zero uses 20)
      --max-bytes int          context byte budget, 256-16384 (zero uses 16384)
      --paths strings          relative affected paths
      --project string         registered project
      --query string           bounded lexical query; empty preserves stable ID order
      --repo string            root for explicit watch files (default ".")
      --tags strings           matching tags
      --watch strings          explicit relative input files to hash (max 16)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory stats

```text
Print project memory occupancy and current status counts (JSON)

Usage:
  sbx memory stats [flags]

Flags:
  -h, --help             help for stats
      --project string   registered project

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx memory status

```text
Read the recorded memory mode and snapshot without Docker (JSON)

Usage:
  sbx memory status <task> [flags]

Flags:
      --attempt string   specific recorded attempt ID (default: current session)
  -h, --help             help for status
      --recalls          read current session runtime recall records without Docker (JSON)
      --scope string     task namespace: git or general (default "git")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx net

```text
Inspect and adjust what tasks can reach on the network

Usage:
  sbx net [command]

Available Commands:
  allow       Add hosts to the allowlist (~/.sbx/config.toml, or --project) and reload running tasks
  denied      List the hosts the proxy denied (omit task to cover every task in this workspace)

Flags:
  -h, --help   help for net

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx net [command] --help" for more information about a command.
```

## sbx net allow

```text
Add hosts to the allowlist (~/.sbx/config.toml, or --project) and reload running tasks

Usage:
  sbx net allow <host>... [flags]

Flags:
  -h, --help      help for allow
      --project   write to <repo>/.sbx/sandbox.toml instead, so the whole team gets it

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx net denied

```text
List the hosts the proxy denied (omit task to cover every task in this workspace)

Usage:
  sbx net denied [task] [flags]

Flags:
      --all              also show policy blocks, known telemetry and auth failures
  -h, --help             help for denied
      --since duration   only look this far back, e.g. 2h (default: everything)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx path

```text
Print a task's working directory (omit task for main, the repo root): cd $(sbx path <task>)

Usage:
  sbx path [task] [flags]

Flags:
  -h, --help   help for path

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx policy

```text
Inspect the fixed administrator policy and effective ceilings

Usage:
  sbx policy [command]

Available Commands:
  show        

Flags:
  -h, --help   help for policy

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx policy [command] --help" for more information about a command.
```

## sbx policy show

```text
Usage:
  sbx policy show [flags]

Flags:
  -h, --help   help for show

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx port

```text
Expose a port from the task on 127.0.0.1 (--rm takes it back)

Usage:
  sbx port <task> <port> [flags]

Flags:
  -h, --help   help for port
      --rm     remove the forwarder for this port (omit the port to remove all of them)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx prep

```text
prep runs a docker build on the host, where you still have intranet access and credentials,
and seeds the result into each new task's dependency volumes. The task container itself
needs no private network configuration, and never sees the credentials.

Usage:
  sbx prep [command]

Available Commands:
  build       Build the prep image (use --check to report without seeding)
  drop        Remove prep images for this workspace
  init        Write a commented prep.Dockerfile template
  reseed      Re-seed a task's dependency volumes from the current prep image (destructive)
  show        Show the current prep image, whether it drifted, and which tasks were seeded from it

Flags:
  -h, --help   help for prep

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx prep [command] --help" for more information about a command.
```

## sbx prep build

```text
Build the prep image (use --check to report without seeding)

Usage:
  sbx prep build [flags]

Flags:
      --check   build and report, but do not seed anything
  -h, --help    help for build

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx prep drop

```text
Remove prep images for this workspace

Usage:
  sbx prep drop [flags]

Flags:
      --all    also remove the image the current config points at
  -h, --help   help for drop

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx prep init

```text
Write a commented prep.Dockerfile template

Usage:
  sbx prep init [flags]

Flags:
      --force         overwrite an existing file
  -h, --help          help for init
      --lang string   comment language of the template: en | zh (default "en")

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx prep reseed

```text
Re-seed a task's dependency volumes from the current prep image (destructive)

Usage:
  sbx prep reseed <task> [flags]

Flags:
  -h, --help   help for reseed
      --yes    skip the confirmation (for scripts)

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx prep show

```text
Show the current prep image, whether it drifted, and which tasks were seeded from it

Usage:
  sbx prep show [flags]

Flags:
  -h, --help   help for show

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx run

```text
Create or resume a task and start the agent in its sandbox (omit task for main)

Usage:
  sbx run [task] [flags]

Flags:
      --agent string            agent for this run: claude or codex (overrides default_agent without changing config files)
      --base string             starting point for the new branch (default: current HEAD)
      --cloud-mcp               let this task reach Claude's cloud connectors (off by default; see ADR 0015)
  -d, --detach                  start the task without attaching to it
      --envelope string         alias for --spec; accepts v2 tasks only
      --fresh                   start a new conversation instead of continuing this task's last one
  -h, --help                    help for run
      --jsonl                   write machine-readable execution events and result to stdout (headless only)
      --memory string           memory mode for this Git run: native, managed or off; mode changes require --fresh
      --memory-project string   trusted local project ID for managed memory (otherwise use repository binding)
      --memory-query string     lexical query for managed memory; changed selectors require a new conversation
      --net string              network mode for this run: open (default, everything allowed) or allowlist
  -p, --prompt string           headless: run this prompt and exit instead of opening the session ("-" reads stdin)
      --proxy string            egress proxy for this task: shared (default, one squid for everyone) or dedicated (its own sidecar)
      --spec string             run a v2 task from a file or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx schema

```text
List or export bundled JSON Schemas without configuration or Docker

Usage:
  sbx schema [name] [flags]

Flags:
  -h, --help   help for schema

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx shell

```text
Open a bash shell in the task's container

Usage:
  sbx shell <task> [flags]

Flags:
  -h, --help   help for shell

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx stop

```text
Stop the task's container, keeping everything; stops sbx-proxy with the last task

Usage:
  sbx stop <task> [flags]

Flags:
  -h, --help   help for stop

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task

```text
Run and inspect general tasks with registered inputs and delivery targets

Usage:
  sbx task [command]

Available Commands:
  apply       
  approve     
  clean       Remove idle task runtime resources, retaining workspace, logs, artifacts and receipts
  deliver     
  list        List durable general tasks without Git, configuration or Docker
  logs        Read current or retained attempt logs without Git or Docker
  prune       Explicitly prune a reconciled artifact, retaining history and delivery targets
  reconcile   
  recover     Stop orphaned runtime and reconcile interrupted execution without replaying effects
  reject      
  run         
  status      Read general-task records without Git, configuration or Docker
  stop        Cancel execution and stop owned containers, retaining all facts
  verify      

Flags:
  -h, --help   help for task

Global Flags:
  -v, --verbose   print every docker and git command sbx runs

Use "sbx task [command] --help" for more information about a command.
```

## sbx task apply

```text
Usage:
  sbx task apply --spec <file|-> [flags]

Flags:
  -h, --help          help for apply
      --spec string   general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task approve

```text
Usage:
  sbx task approve --spec <file|-> [flags]

Flags:
  -h, --help              help for approve
      --reviewer string   operator identity recorded with the review
      --spec string       general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task clean

```text
Remove idle task runtime resources, retaining workspace, logs, artifacts and receipts

Usage:
  sbx task clean <task> [flags]

Flags:
  -h, --help   help for clean

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task deliver

```text
Usage:
  sbx task deliver --spec <file|-> [flags]

Flags:
  -h, --help          help for deliver
      --spec string   general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task list

```text
List durable general tasks without Git, configuration or Docker

Usage:
  sbx task list [flags]

Flags:
  -h, --help   help for list
      --json   print versioned task list JSON

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task logs

```text
Read current or retained attempt logs without Git or Docker

Usage:
  sbx task logs <task> [flags]

Flags:
      --attempt string   recorded attempt ID (default latest)
  -f, --follow           follow this attempt until its record closes
  -h, --help             help for logs
  -n, --tail int         last n lines; 0 means all

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task prune

```text
Explicitly prune a reconciled artifact, retaining history and delivery targets

Usage:
  sbx task prune <task> <attempt> [flags]

Flags:
  -h, --help   help for prune

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task reconcile

```text
Usage:
  sbx task reconcile --spec <file|-> [flags]

Flags:
  -h, --help          help for reconcile
      --spec string   general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task recover

```text
Stop orphaned runtime and reconcile interrupted execution without replaying effects

Usage:
  sbx task recover <task> [flags]

Flags:
  -h, --help   help for recover

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task reject

```text
Usage:
  sbx task reject --spec <file|-> [flags]

Flags:
  -h, --help              help for reject
      --reviewer string   operator identity recorded with the review
      --spec string       general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task run

```text
Usage:
  sbx task run --spec <file|-> [flags]

Flags:
  -h, --help          help for run
      --spec string   general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task status

```text
Read general-task records without Git, configuration or Docker

Usage:
  sbx task status <task> [flags]

Flags:
  -h, --help   help for status
      --json   print versioned general-task status JSON

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task stop

```text
Cancel execution and stop owned containers, retaining all facts

Usage:
  sbx task stop <task> [flags]

Flags:
  -h, --help   help for stop

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx task verify

```text
Usage:
  sbx task verify --spec <file|-> [flags]

Flags:
  -h, --help          help for verify
      --spec string   general task JSON (maximum 1 MiB), or - for stdin

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx trust

```text
Review what this repo's .sbx/ contains and record it as trusted

Usage:
  sbx trust [flags]

Flags:
  -h, --help   help for trust
      --show   only show what changed, do not record anything
  -y, --yes    record it without asking

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx upgrade

```text
Upgrade claude in the sandbox to the latest version (rebuilds the agent layer; new tasks pick it up)

Usage:
  sbx upgrade [flags]

Flags:
  -h, --help   help for upgrade

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```

## sbx version

```text
Print application and protocol version information

Usage:
  sbx version [flags]

Flags:
  -h, --help   help for version
      --json   print machine-readable protocol capabilities

Global Flags:
  -v, --verbose   print every docker and git command sbx runs
```
