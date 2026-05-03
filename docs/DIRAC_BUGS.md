# Dirac Bug Reports

A working compilation of behaviors observed while integrating Dirac as a Rincon
harness, suitable for triage and possible upstream filing against
`dirac-run`/`dirac` (`~/git/dirac`).

These are not yet filed. Each entry should accumulate evidence (commands,
transcripts, environment) until it is either reproducible enough to file,
disproven, or absorbed into Rincon-side workarounds.

Companion docs: `docs/DIRAC.md` (integration notes), `docs/planning/STAIRCASE.md`
Stair 3 (suitability sweep producing further evidence).

## Status legend

- **Open** — observed but not yet investigated past the field note.
- **Reproducing** — actively trying to capture a tight repro.
- **Filed** — issue opened upstream; link in the entry.
- **Workaround** — Rincon-side mitigation in place; upstream fix still wanted.
- **Closed** — fixed upstream or determined not a bug.

---

## DB-001 — Malformed tool *schema* sent to provider (sharpened)

**Status:** Reproducing — sharp evidence captured 2026-04-28 in
`sweep-out/dirac__summarize_file__mistral__mistral-large-latest/`.

**Observed:** 2026-04-28, during Phase 3b sweep. Dirac fails *before*
the model is invoked: Mistral's API rejects dirac's outbound tool list
with a Zod-style validation error on `tools[16]`:

```
Input validation failed: tools[16].function.parameters: expected record, received undefined
```

The error enumerates every union variant for the tool type and shows
which fields are missing. This means **dirac is constructing a
malformed tool schema in the request body**, not "the model is
emitting bad tool calls." The earlier observations on openrouter/free
and deepseek (where the failure looked like a model error) were
likely the same root cause manifesting as a downstream symptom.

**Earlier weaker observations** (now likely the same bug):

- `dirac` + `openrouter/openrouter/free` on `summarize_file`: emitted a
  `list_files` tool call with no `paths` argument; run failed.
- `dirac` + `deepseek/deepseek-chat` on `review_file`: emitted a
  `search_files` tool call with no `path` argument; run failed.

**Also surfaced:** dirac did not honor `--model mistral-large-latest`
on the Mistral route — the error reports `modelId: "devstral-2512"`,
dirac's apparent default for the `mistral` provider. Worth a separate
DB entry once the tool-schema bug is filed.

**Why it matters:** Both capabilities are pipe-shaped. The input is already
in the prompt; no file discovery is required. Dirac is volunteering tool
calls and then issuing them with malformed arguments, which fails the run
on routes that would otherwise complete a one-shot text task cleanly.

**Hypotheses to test:**

- Is the model emitting the malformed call, or is dirac's tool-call
  serializer dropping required fields between model output and dispatch?
- Does it reproduce when the prompt contains explicit "do not call tools"
  framing? (Rincon's prompts currently do not.)
- Does `--json` mode show the same malformed payload, or is it only
  visible in the plain-text trace?

**Repro template:**

```sh
share/scripts/dirac-sweep.sh summarize_file openrouter openrouter/free README.md
share/scripts/dirac-sweep.sh review_file deepseek deepseek-v4-flash internal/harness/harness.go
```

**Notes:** This is the dominant signal against promoting dirac ahead of
pi as the default agentic harness (per `STAIRCASE.md` Stair 3). Even if
not strictly a dirac bug — it could be a model behavior — dirac
arguably should validate its own tool-call payloads before dispatch and
either retry or surface a clear error to stdout instead of failing the
whole task.

---

## DB-002 — Large internal context defeats cheap-tier routes

**Status:** Open

**Observed:** 2026-04-28, `dirac` + `groq/llama-3.3-70b-versatile` on
`summarize_file`.

**Symptoms:** Groq returned a TPM/request-size error. Dirac's request
weighed roughly **42K tokens** against a Groq on-demand TPM limit of
about 12K. The actual user prompt was small (single file + capability
template).

**Why it matters:** Dirac's own system prompt + tool definitions +
context overhead is large enough that any rate-limited cheap route
becomes unusable for a small smoke test. Pi has a similar problem
(documented as a ~32K system prompt, see `STAIRCASE.md` S1). The
hypothesis that "dirac avoids pi's prompt-size penalty" is *not yet
established* — dirac may have its own structural ceiling.

**Investigation:**

- Measure dirac's effective system-prompt size in tokens with a minimal
  task. Compare to pi's documented ~32K.
- Does dirac expose a way to disable or shorten the system prompt /
  tool-injection block for narrow Tier A capabilities? (Equivalent to
  aider's `--edit-format ask --map-tokens 0 --no-git`.)
- Confirm the 42K figure across runs; one observation might include
  retries.

**Workaround (Rincon-side):** Prefer cheap routes with looser TPM caps
(DeepSeek direct, Mistral Experiment, gemini-2.0-flash-lite) for dirac
smoke. Document Groq on-demand as "not viable for dirac" in
`docs/DIRAC.md` once the system-prompt size is measured.

---

## DB-003 — Gemini Flash incompatible: "Tool call context circulation is not enabled"

**Status:** Open

**Observed:** 2026-04-28, `dirac` + `gemini/gemini-2.5-flash` on Tier A
capabilities.

**Symptom:** Dirac fails before model output with an error message
"Tool call context circulation is not enabled" (or similar — exact
string to be re-captured).

**Why it matters:** Gemini Flash is one of the strongest free-tier
routes. If dirac cannot use it, that closes off a meaningful slice of
the free-tier story for any "dirac as default" path.

**Investigation:**

- Capture the exact error string and stack/log location.
- Identify whether the gating is in dirac (some feature flag or required
  capability check) or upstream Gemini (a per-request setting Dirac is
  not enabling).
- Test against `gemini-2.0-flash` and `gemini-2.0-flash-lite` — does
  the same error occur?

**Notes:** May be the same class of issue as DB-001 — dirac assuming
universal tool-use semantics that don't match every provider's
contract. Or may be a dirac-side feature flag for multi-turn tool
context that Gemini's API does not expose.

---

## DB-004 — Sandbox path assumption (`~/.dirac/data/logs`)

**Status:** Workaround — already documented in `docs/DIRAC.md`.

**Observed:** During non-escalated sandboxed runs, dirac attempted to
write logs under `~/.dirac/data/logs` and failed with a read-only
filesystem error before any model execution.

**Why it matters:** Mostly a sandbox/container-friendliness concern.
For Rincon's normal user-level systemd deployment this is a non-issue.
Dirac could be more graceful: if the log directory is unwritable,
either degrade to stderr-only logging or fail with a clear error
pointing at the directory rather than aborting mid-startup.

**Repro:**

```sh
# In a sandbox where $HOME is read-only:
dirac -y --provider openrouter --model openrouter/free <<<"hello"
```

**Workaround:** Use `--config <writable-path>` or pre-create
`~/.dirac/data/logs` with write permission.

---

## DB-005 — Exit code does not reflect provider/runtime failures

**Status:** Workaround — Rincon now classifies failures from
stdout/stderr text rather than relying on exit codes.

**Observed:** 2026-04-28 across multiple smoke runs. Dirac (and aider)
exit `0` even when the transcript contains DNS errors, provider rate
limits, or malformed tool-call failures.

**2026-04-28 update — scope widened:**

- Dirac exits 1 on hard pre-request failures (auth 401, invalid model
  400). The original DB-005 scope was mid-execution soft failures.
  These are likely different code paths.
- **Opencode shares this bug.** Opencode exits 0 on both auth 401 and
  bad-model 400 errors. Same class of issue: the CLI treats provider
  errors as non-fatal to the process.
- Pi does NOT have this bug: exits 1 on auth failure.

**Why it matters:** Harness exit code is the most natural signal a
caller would use to detect failure. When the runner exits 0 on a
runtime failure, downstream code either treats noise as success or
must build text-based classifiers (Rincon now does the latter — see
`execHarness` failure classification).

**Ask:** Dirac should exit non-zero when the underlying provider call
errored, when a tool call failed in a way that aborted the task, or
when no useful output was produced.

**Workaround:** Rincon's `execHarness` now scans combined stdout/stderr
for known provider-error patterns and reclassifies the outcome to
`retryable_failure` even on exit 0.

---

## DB-006 — Model flag silently overridden by dirac's per-provider default

**Status:** Open

**Observed:** 2026-04-28, `dirac --provider mistral --model mistral-large-latest`
on `summarize_file`. The provider error response reports
`modelId: "devstral-2512"` — a different model than the one
requested. Dirac apparently uses its own per-provider default model
(persisted via `auth`/`config` settings) and ignores `--model` on the
CLI in some path.

**Why it matters:** Rincon's RouteResolution promises truthful
requested-model reporting. If dirac silently substitutes the model,
outcome metadata becomes a lie and sweeps cannot trust their own
labels. Phase 3b verdicts about "model X works on harness Y" become
unreliable.

**Investigation:**

- Verify the substitution by re-running with verbose logging.
- Check `~/.dirac/data/` settings to see whether dirac persisted a
  default that overrides `--model`.
- Read `~/git/dirac/cli/src/index.ts` model-resolution path: does
  `--model` always update the active model, or only the
  per-provider stored model?

**Repro:**

```sh
dirac -y --provider mistral --model mistral-large-latest <<<"hello"
# observe what model the request actually carries
```

---

## DB-007 — Silent hang on DeepSeek provider

**Status:** Open

**Observed:** 2026-04-28, `dirac --provider deepseek --model deepseek-v4-flash`
on `scan_repo` (Tier B, no input file). Dirac produced zero output
(stdout and stderr both empty) for 7+ minutes before being killed.

**Why it matters:** A silent hang is worse than an error — it wastes
the caller's time and timeout budget with no diagnostic signal. Rincon's
timeout mechanism catches this at the process level, but the lack of
any stderr or stdout makes failure classification impossible.

**Investigation:**

- Does it reproduce on Tier A (e.g. summarize_file) with the same route?
- Is DeepSeek responding at all, or is the request never reaching the
  provider?
- Does `--json` mode produce any output during the hang?

**Repro:**

```sh
timeout 120 dirac -y --provider deepseek --model deepseek-v4-flash <<<"hello"
```

## Adding new entries

Bug entries should record:

- **Status** (open/reproducing/filed/workaround/closed).
- **Date observed** and the route/command that produced the symptom.
- **Symptom** — exact error text where possible.
- **Why it matters** for Rincon's harness story.
- **Hypotheses / investigation** steps not yet taken.
- **Repro template** — a one-line command, ideally via
  `share/scripts/dirac-sweep.sh`.
- **Workaround** if Rincon has one in place.

Once an entry is tight enough to file, link the upstream issue and move
the status to **Filed**. Once fixed upstream, move to **Closed** and
note the version that fixed it.
