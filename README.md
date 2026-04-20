# Rincon

## Agentic LLM Pull Request workflow

For open source projects hosted on github, gitlab, etc, there are web-based workflows
for submitting issues, bug reports, feature requests, or full-on code changes via
pull requests or merge requests.  These will be referred to as `artifacts`.

These artifact-driven web workflows are useful for collaboration, commentary,
code review, and visualization, particularly in a public arena.
Tools like *Claude Code* or *ChatGPT Codex* can edit and commit to a local git repo,
but they aren't necessarily configured to submit public issues or code changes.

### Drive-by PRs

There is a concern for undirected, drive-by LLM spam on open source repos.

Rincon is not for this purpose.
Rincon is a tool designed for a repo owner to manage the rate and direction
of agentic artifacts.

## Basic Concept

* Schedule: A configurable systemd timer defaults to daily
* Activity: Agent LLM wakes up with no context, other than repo-specific instructions for agentic activity.
* Control: Rincon Agent may have `N` PRs in flight, say `N=1`
* Rule: If there is an open Rincon  PR, it reads the PR, scans the repo, and adds a clarifying comment.
* Rule: If allowed to make a new PR, it looks for a roadmap or any planning docs, picks a concern, submits a PR.
* Control: The repo owner closes the artifacts, either dismissed or accepted
