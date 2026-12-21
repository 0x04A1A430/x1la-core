# Issue tracker: GitHub issues and pull requests (0x04A1A430/x1la-core)

This repository is `0x04A1A430/x1la-core`; upstream is `XTLS/Xray-core`. Issues and PRs are enabled on this repo.

## Always pass -R

A bare `gh` command can resolve to the wrong repository. Name the repository on every call: `-R 0x04A1A430/x1la-core` for this repo, `-R XTLS/Xray-core` only for upstream issues and PRs. Details and failing calls: `.claude/skills/xray-pr-review/GH.md`.

## The spec for a change

- **Issue**: `gh issue view <number> -R 0x04A1A430/x1la-core --json title,body,state,labels,comments`
- **PR body**: `gh pr view <number> -R 0x04A1A430/x1la-core --json title,body,baseRefName,headRefName,headRefOid`
- **Linked issues**: `gh api graphql -f query='query($n:Int!){repository(owner:"0x04A1A430",name:"x1la-core"){pullRequest(number:$n){closingIssuesReferences(first:20){nodes{number title state}}}}}' -F n=<number>`
- **Upstream issues** cited as `XTLS/Xray-core#NNNN`: `gh issue view <NNNN> -R XTLS/Xray-core --json title,state,body,comments`
- **PR discussion**: `gh pr view <number> -R 0x04A1A430/x1la-core --json comments,reviews`

Use `--json`: plain `gh pr view` and `--comments` fail with the Projects (classic) deprecation error.

## Coding standards

The standards are the named sections of `AGENTS.md`:

- Mandatory TDD workflow
- Go implementation standards
- Protocol invariants
- Performance workflow
- Required test tiers
- E2E and benchmark hygiene
- Dependencies and licensing
- Git and workspace discipline
- Definition of done

`docs/FORK.md` lists behavior that differs from upstream on purpose; it overrides upstream expectations.

## When a skill says "publish to the issue tracker"

Open or comment on an issue in `0x04A1A430/x1la-core`; include the text in the PR body when the change ships as a PR.

## When a skill says "fetch the relevant ticket"

Fetch the issue or PR body and linked issues as above.
