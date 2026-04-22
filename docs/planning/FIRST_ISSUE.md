# first_issue.md — context for filing the Rincon MVP issue on rickhull/envfile

## Target

Repo:   rickhull/envfile
Label:  rincon
Format: GitHub Issue

## Title

format=shell: support inline trailing comments (POSIX sh gap)

## Body

### Summary

`format=shell` rejects inline trailing comments, but POSIX `sh` accepts
them. This is a spec gap: the format claims shell-sourceable semantics but
diverges from POSIX on a common authoring pattern.

### POSIX sh behavior

```sh
$ printf 'KEY=value # comment\n' > t.env && sh -c '. t.env; echo "$KEY"'
value

$ printf 'KEY=value#nospace\n' > t.env && sh -c '. t.env; echo "$KEY"'
value#nospace

$ printf 'KEY="value" # comment\n' > t.env && sh -c '. t.env; echo "$KEY"'
value

$ printf "KEY='value' # comment\n" > t.env && sh -c '. t.env; echo "$KEY"'
value
```

The POSIX rule: a space before `#` ends the token and begins a comment.
A `#` with no preceding space is literal. This applies to unquoted,
double-quoted, and single-quoted value forms alike.

### Current format=shell behavior

`shell/README.md` currently states:

> No inline comments. A `#` appearing after a key or value is not special.

And the constraint table:

| Condition              | Result      |
|------------------------|-------------|
| Inline `#` after value | not special |

`shell/rejected/rejected.env` explicitly tests this case:

```
INLINE_HASH_SPACE=value #not a comment
```

Error: `LINE_ERROR_VALUE_INVALID_CHAR` (the space is the invalid char).

Meanwhile `COLOR=#ff0` and `HASH_IN_VALUE=val#ue` are correctly accepted —
the issue is specifically the `<space>#` sequence.

### Requested change

Adopt POSIX `sh` semantics: treat `<space>#` in a value as the start of
a trailing comment; strip from that point to end-of-line before validation
and dump.

This would make the following valid:

```sh
RINCON_GH_APP_ID=REQUIRED       # numeric App ID from GitHub App settings
RINCON_GH_INSTALLATION_ID=REQUIRED  # from .../installations/<ID>
KEY=value                       # any trailing comment
KEY="quoted value"              # also valid in sh
KEY='quoted value'              # also valid in sh
```

And keep these unchanged:

```sh
COLOR=#ff0          # no preceding space — literal, already accepted
HASH=val#ue         # no preceding space — literal, already accepted
```

### Motivation

Annotated config templates are a natural use case for `format=shell`. Inline
comments are the standard way to document individual keys and are widely
expected by users familiar with dotenv tooling, Docker Compose, and systemd
`EnvironmentFile=`. Aligning with POSIX `sh` removes a surprising divergence
and makes the format easier to author correctly.
