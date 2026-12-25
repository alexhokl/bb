---
name: bb-cli
description: Use when the user asks to fetch, list, create, update, manage, or merge BitBucket pull requests, repositories, and projects, or to start Bitbucket Pipelines or check their status and logs, directly from the terminal.
---

# bb-cli Skill

This skill provides `opencode` with the ability to interact with BitBucket via the local `bb` command-line application.

## Plan / Ask Mode (Read-Only)

Before executing any command, check whether a `<system-reminder>` block containing `Plan mode ACTIVE` is present in your current context. If it is, you are in **read-only mode** and MUST NOT execute any command that creates, updates, deletes, or merges data.

**Forbidden in read-only mode:**
- `bb pr` (create pull request)
- `bb update pr` / `bb approve` / `bb decline` / `bb merge`
- `bb create branch-permission` / `bb update branch-permission` / `bb delete branch-permission`
- `bb create pipeline` (starts a pipeline, which may deploy)
- `bb update pipeline-config` (enables or disables Pipelines)
- `bb create deploy-key` / `bb delete deploy-key`
- Any command with side effects on the remote repository

**Allowed in read-only mode:**
- `bb list pr` / `bb get pr` / `bb list comments` / `bb list repos` / `bb list workspaces`
- `bb list branch-permissions` / `bb get branch-permission`
- `bb list ssh-keys` / `bb list repository-permissions` / `bb get repository-permission` / `bb list deploy-keys`
- `bb list pipelines` / `bb get pipeline` (including `--wait`) / `bb get pipeline-log`
- `bb get pipeline-config` / `bb get pipeline-ssh-key`
- Any read-only fetch or inspection command

If the user requests a mutating operation while in read-only mode, respond:
> "I am currently in plan/read-only mode. I can describe what this operation would do, but I will not execute it until plan mode ends."

## Prerequisites
1. The `bb` binary must be compiled and available in the system's PATH. If not compiled, it can be built from source in the repository using `go install` or downloaded from its releases page.
2. A configuration file must exist at `~/.bb.yml` containing:
   ```yaml
   client_id: your-client-id
   client_secret: your-client-secret
   port: 8080 # or any available local port for the OAuth flow
   ```
3. The user must be logged in. The command `bb login` will open a browser to authenticate and store access tokens.
   Alternatively, set `BB_API_EMAIL` and `BB_API_TOKEN` (an Atlassian API token with Bitbucket scopes) for the command; they take precedence over OAuth, without login or configuration file. `bb create ssh-key` only works this way, as Bitbucket refuses OAuth tokens for it.
4. Many `bb` commands that operate on repositories (like creating/listing PRs) infer the repository context from the local git repository. Ensure the working directory is inside a cloned git repository linked to BitBucket when running those.

## How to use this skill
When the user asks to manage or fetch BitBucket pull requests, repositories, or other entities, follow these steps:
1. Verify `bb` is accessible by running `bb --help` in the bash tool.
2. Formulate the appropriate command based on the user's intent using the provided examples below.
3. Execute the command using the `bash` tool.

## Key Commands & Workflows

### 1. Pull Requests
To list pull requests for the current repository:
```bash
bb list pr [--source <branch>] [--destination <branch>] [--detail]
```

To create a new pull request:
```bash
bb pr -t "<title>" -m "<description>" [-s <source-branch>] [-d <destination-branch>]
```

To view details of a specific pull request:
```bash
bb describe -i <pr-id>
```

To approve, decline, or unapprove a pull request:
```bash
bb approve -i <pr-id>
bb decline -i <pr-id>
bb unapprove -i <pr-id>
```

To merge a pull request:
```bash
bb merge -i <pr-id> [--strategy <merge_commit|no_commit|squash>] [--close-source-branch=true|false]
```

To update the title or description of a pull request (fields not given are kept; `--append` adds the text after the current description, separated by a blank line):
```bash
bb update pr -i <pr-id> [-t "<title>"] [-m "<description>" | -f <markdown-file>] [--append]
```
- Must be run inside the pull request's repository (the repository is inferred from the git remote).
- Prefer `-f` with a file for multi-line Markdown descriptions.

To add a comment to a pull request:
```bash
bb comment -i <pr-id> -m "<comment body>"
```

To list the comments of a pull request (threaded, with file and line for comments on code):
```bash
bb list comments -i <pr-id> [-f text|json]
```
- Must be run inside the pull request's repository (the repository is inferred from the git remote).
- Text output (default): one thread per top-level comment, ordered by creation time. Each comment has a header `#<comment-id> <author> (<time>) [<path>:<line>]` followed by its indented body; the `[<path>:<line>]` location appears only on inline (code) comments, with an `(old)` suffix when the line is on the old side of the diff. Replies are indented a further 4 spaces and deleted comments show `(deleted)`.
- `--format json` prints the raw BitBucket comment objects as an array (`[]` when there are none). Prefer it when processing comments programmatically (e.g. `parent.id`, `inline.path`, `inline.to`, `content.raw`).

To checkout the branch of a pull request locally:
```bash
bb checkout -i <pr-id>
```

### 2. Exploring Repositories & Projects
To list repositories in a workspace:
```bash
bb list repos -w <workspace-slug> [-p <project-key>]
```

To list projects in a workspace:
```bash
bb list projects -w <workspace-slug>
```

To update a repository (move it to another project and/or change its main branch; fields not given are kept):
```bash
bb update repository -w <workspace-slug> -s <repo-slug> [-p <project-key>] [-b <main-branch>]
```
- The branch given to `-b` must already exist on the remote. Change the main branch before deleting the old one, as BitBucket does not allow deleting the main branch.

### 3. Users & Permissions
To show the currently authenticated user:
```bash
bb whoami
```

To list users in a workspace:
```bash
bb list users -w <workspace-slug>
```

To check repository permissions (only those granted directly to users and groups):
```bash
bb list repository-permissions -w <workspace-slug> -s <repo-slug>
```

To check the effective permission of the current user on a repository (`admin`, `write`, `read`, or `none ... (no access)`), including access through groups or workspace admin; `-w`/`-s` default to the current repository:
```bash
bb get repository-permission [-w <workspace-slug>] [-s <repo-slug>]
```

To list the SSH keys of the current user (all pages; each line is uuid, comment, `[label]` and, when known, `(last used <time>)`), e.g. to check a deploy key such as Looker's is still registered:
```bash
bb list ssh-keys | grep -i <label>
```

Access keys (deploy keys) are SSH keys owned by a repository or a project, not by a user. In Bitbucket Cloud they are **read-only** (clone/fetch, no push), so they cannot replace a personal key for a tool that pushes, such as Looker. `-w`/`-s` default to the current repository; pass `-p <project-key>` (with `-w`, or inside a repository of that workspace) for the keys of a project instead (`-s` and `-p` cannot both be given). Aliases: `access-key(s)`.
```bash
bb list deploy-keys [-w <workspace-slug>] [-s <repo-slug> | -p <project-key>]
bb create deploy-key [-w <workspace-slug>] [-s <repo-slug> | -p <project-key>] -l <label> [-k "<public key>"]   # or pipe the key on stdin
bb delete deploy-key [-w <workspace-slug>] [-s <repo-slug> | -p <project-key>] -i <id>
```
Each line of output is tab-separated: ID, label, comment, `added <time>`, `last used <time>` (or `never used`) and `by <user>`. Project keys need the `project:admin` scope on the OAuth consumer; a 403 listing `"required": ["project", "project:admin"]` means the scope must be added to the consumer in Bitbucket and `bb login` run again.

### 4. Branch Permissions (Branch Restrictions)
Manage branch restriction rules (push/force/delete restrictions, merge checks, required approvals, etc.) on a repository. `-w/--workspace` and `-s/--slug` are optional on all of these — if omitted, they are inferred from the git remote of the current directory (like `bb list environment`).

List branch permission rules (rendered as a table):
```bash
bb list branch-permissions [-w <workspace-slug>] [-s <repo-slug>] [--kind <kind>] [--pattern <glob>]
```

Get details of a specific rule:
```bash
bb get branch-permission [-w <workspace-slug>] [-s <repo-slug>] --id <rule-id>
```

Create a new rule (either `--pattern` for a glob match, or `--branch-type` for a branching-model match; only one may be given):
```bash
bb create branch-permission [-w <workspace-slug>] [-s <repo-slug>] --kind <kind> (--pattern <glob> | --branch-type <production|development|bugfix|release|feature|hotfix>) [--value <n>] [--users <uuid1,uuid2>] [--groups <slug1,slug2>]
```

Update an existing rule (only supplied fields are changed):
```bash
bb update branch-permission [-w <workspace-slug>] [-s <repo-slug>] --id <rule-id> [--kind <kind>] [--pattern <glob> | --branch-type <type>] [--value <n>] [--users <uuid1,uuid2>] [--groups <slug1,slug2>]
```

Delete a rule:
```bash
bb delete branch-permission [-w <workspace-slug>] [-s <repo-slug>] --id <rule-id>
```

Valid `--kind` values include: `push`, `force`, `delete`, `restrict_merges`, `require_tasks_to_be_completed`, `require_approvals_to_merge`, `require_default_reviewer_approvals_to_merge`, `require_no_changes_requested`, `require_passing_builds_to_merge`, `require_commits_behind`, `reset_pullrequest_approvals_on_change`, `smart_reset_pullrequest_approvals`, `reset_pullrequest_changes_requested_on_change`, `require_all_dependencies_merged`, `enforce_merge_checks`, `allow_auto_merge_when_builds_pass`.

**Read-only mode note:** `bb list branch-permissions` and `bb get branch-permission` are safe in plan/read-only mode; `create`/`update`/`delete branch-permission` are mutating and forbidden in that mode.

### 5. Environments
The CLI also supports interacting with environments and variables.
- `bb list environment`
- `bb list environment-variable`
- `bb create environment`
- `bb create environment-variable`

### 6. Pipelines
Start Bitbucket Pipelines runs of the repository in the current directory, and check their status and logs. `bb create pipeline` is mutating; the others are read-only and safe in plan/read-only mode.

- `bb create pipeline` — start a pipeline on the head of a branch and print it like `bb get pipeline` (alias `pl`). A branch pipeline often deploys (e.g. `staging`, `demo`), so start one only when the user asks.
  - `-b, --branch <name>`: the branch to build; defaults to the current branch
  - `-c, --custom <name>`: run a custom pipeline (under `custom:` in `bitbucket-pipelines.yml`) instead of the branch's pipeline
  - `-f, --format text|json`
  - `-w, --wait` with `--interval <seconds>` (default 10): poll until the pipeline completes; exits non-zero unless the result is `SUCCESSFUL`
  - To re-run a branch in several repositories, run it from each local checkout: `(cd <checkout> && bb create pipeline -b demo)`

- `bb list pipelines` — recent pipelines, newest first (aliases `pipeline`, `pl`)
  - `-b, --branch <name>`: only pipelines of a branch
  - `-s, --status <status>`: only pipelines with a status, e.g. `SUCCESSFUL`, `FAILED`, `STOPPED`, `IN_PROGRESS`, `PENDING`
  - `-n, --limit <n>`: number of pipelines (default 10, max 100)
  - `-f, --format text|json`
- `bb get pipeline` — status, target, commit, duration, web URL and steps of one pipeline (alias `pl`)
  - `-n, --build-number <n>`: the pipeline to show; defaults to the latest pipeline of the current branch
  - `-f, --format text|json` (JSON includes a `steps` array)
  - `-w, --wait` with `--interval <seconds>` (default 10): poll until the pipeline completes; exits non-zero unless the result is `SUCCESSFUL`, e.g. `bb get pipeline -w && bb merge -i 12`
- `bb get pipeline-log` — raw build log of each step of one pipeline, each preceded by a `==> <step> <status>` header (alias `pll`); a step that has not run prints `(no log available)`
  - `-n, --build-number <n>`: the pipeline; defaults to the latest pipeline of the current branch
  - `-s, --step <name>`: only the step with this name (case-insensitive); an unknown name fails with the list of step names
  - To see why a pipeline failed: `bb get pipeline -n <n>` to find the failed step, then `bb get pipeline-log -n <n> -s <step>`

#### Pipelines settings of a repository
These take `-w, --workspace` and `-s, --slug`, defaulting to the repository in the current directory, so they also work on repositories that are not checked out.

- `bb get pipeline-config` — whether Pipelines is enabled (alias `plc`); `-f text|json`. A repository where Pipelines was never set up shows `disabled`; an unknown repository is an error.
- `bb update pipeline-config --enable | --disable` — turn Pipelines on or off (alias `plc`); `-f text|json`. Mutating.
- `bb get pipeline-ssh-key` — print the public key of the repository's Pipelines SSH key pair (alias `plk`), ready to pipe into `bb create deploy-key`. The API cannot generate a key pair: when there is none, generate it in Repository settings → Pipelines → SSH keys.

Set up Pipelines on a new repository (e.g. `mono`, whose builds fetch `gravity.core`):

```bash
bb update pipeline-config -w gravitysupplychain -s mono --enable
# Manual, no REST API: Repository settings → Pipelines → Dynamic pipelines → select the provider (e.g. dynamic-pipelines-provider)
bb get pipeline-ssh-key -w gravitysupplychain -s mono \
  | bb create deploy-key -w gravitysupplychain -s gravity.core -l "mono pipelines"
bb list deploy-keys -w gravitysupplychain -s gravity.core
```

Freeze a repository that moved elsewhere: `bb update pipeline-config -w <workspace> -s <repo> --disable`.

Statuses are the result of a completed pipeline (`SUCCESSFUL`, `FAILED`, `ERROR`, `STOPPED`, `EXPIRED`) or the stage of an in-progress one (`RUNNING`, `PAUSED`), otherwise `PENDING`.

*(Note: Discover more flags and nested subcommands using `bb <command> --help` if needed)*