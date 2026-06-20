---
name: issue-tracker
description: >-
  Creates and updates markdown issue files in issue-tracker/ with structured
  fields (Title, Description, GitHub PR, Status, Type, Severity, Child of,
  Parent of, Data, Summary). Use when invoked with create or add, when tracking
  agent work as issues, when logging chat summaries to issues, or when linking
  parent/child issues for spawned sub-agents.
disable-model-invocation: true
---

# Issue Tracker

Manage project issues as markdown files in `issue-tracker/` at the project root.

## Invocation

The first argument is the mode:


| Mode     | Action                                                           |
| -------- | ---------------------------------------------------------------- |
| `create` | Create a new issue file with the next `ISSUE-XXX` number         |
| `add`    | Append agent chat summary and issue details to an existing issue |


Example: `/issue-tracker create` or `/issue-tracker add`

## Issue file format

Each issue lives at `issue-tracker/ISSUE-XXX.md` and must include these sections in order:

```markdown
# ISSUE-XXX: [Title]

## Description
[Issue description]

## GitHub PR Details
[PR URL, branch, or None]

## Status
Open | In Progress | Done

## Type
FEAT | Bug | Task

## Severity
[Low | Medium | High | Critical | None]

## Child of
None

## Parent of
None

## Data
[Structured or freeform supporting data — logs, repro steps, config snippets, metrics, links, JSON, etc.]

## Summary

### YYYY-MM-DD HH:MM — Agent session
[Chat summary and progress notes]
```

Use [template.md](template.md) when creating files.

## Issue numbering

- Format: `ISSUE-001`, `ISSUE-002`, … (3-digit zero-padded)
- Scan `issue-tracker/ISSUE-*.md` and assign max + 1
- Or run: `bash .cursor/skills/issue-tracker/scripts/next-issue-number.sh`

## Mode: create

1. Ensure `issue-tracker/` exists (`mkdir -p issue-tracker`)
2. Allocate the next issue number
3. Gather fields from conversation context; ask for missing required values:
  - **Title** (required)
  - Description, GitHub PR Details, Status, Type, Severity, Data (optional — use sensible defaults)
4. Write `issue-tracker/ISSUE-XXX.md` from the template
5. Tell the user the new issue number and file path

**Defaults when not provided:**


| Field             | Default                 |
| ----------------- | ----------------------- |
| Status            | Open                    |
| Type              | Task                    |
| Severity          | None                    |
| Child of          | None                    |
| Parent of         | None                    |
| Data              | None                    |
| GitHub PR Details | None                    |
| Summary           | Empty (ready for `add`) |


## Mode: add

1. Identify the issue being worked on (conversation context, open file, or user mention)
2. **Confirm the issue number with the user before writing.** Use AskQuestion or ask directly:
  - "Add summary to ISSUE-003?"
  - If unclear, list recent issues from `issue-tracker/` and ask which one
3. If the issue file does not exist, run the **create** workflow first, then continue
4. Append a new dated entry under **Summary**:
  ```markdown
   ### YYYY-MM-DD HH:MM — Agent session
   [Concise chat summary: goal, actions taken, outcome, blockers]
  ```
5. Update other fields (Status, GitHub PR Details, Data, etc.) only when the session changed them
6. Confirm what was written and to which issue

**Never skip issue-number confirmation on `add`.**

## Sub-agent parent/child linking

When this agent spawned sub-agents (Task tool):

1. Ensure the **parent** issue exists (create if needed); note its number (e.g. `ISSUE-005`)
2. For **each sub-agent**, run **create** with:
  - Title reflecting the sub-agent task
  - **Child of**: parent issue number (e.g. `ISSUE-005`)
  - Summary: sub-agent scope and result
3. Update the **parent** issue **Parent of** field:
  - `None` → `ISSUE-006`
  - `ISSUE-006` → `ISSUE-006, ISSUE-007` (comma-separated)
4. Each **child** issue must have **Child of** set to the parent number

Do not cite sub-agent transcript IDs in issue files — use issue numbers only.

## Field reference


| Field     | Values / notes                                                                                                         |
| --------- | ---------------------------------------------------------------------------------------------------------------------- |
| Status    | `Open`, `In Progress`, `Done`                                                                                          |
| Type      | `FEAT` (feature request), `Bug`, `Task`                                                                                |
| Severity  | `Low`, `Medium`, `High`, `Critical`, or `None`                                                                         |
| Child of  | Parent issue number or `None`                                                                                          |
| Parent of | Comma-separated child issue numbers or `None`                                                                          |
| Data      | Artifacts for the issue: error output, repro steps, env vars, file paths, API payloads, screenshot links, tables, JSON |


## Examples

**Create:**

```
User: /issue-tracker create — Fix login timeout bug
→ Creates issue-tracker/ISSUE-001.md with Type: Bug, Status: Open
```

**Add:**

```
User: /issue-tracker add
Agent: "Add summary to ISSUE-001? (Fix login timeout bug)"
User: Yes
→ Appends session summary; updates Status to In Progress if applicable
```

**Sub-agents:**

```
Parent ISSUE-010 explores codebase; spawns sub-agents for API + UI
→ ISSUE-011 (Child of: ISSUE-010), ISSUE-012 (Child of: ISSUE-010)
→ ISSUE-010 Parent of: ISSUE-011, ISSUE-012
```

