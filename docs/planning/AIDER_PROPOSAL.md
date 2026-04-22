Short answer: **very little, and that’s actually why it fits so well.**

Aider is intentionally *not* trying to be what Rincon is becoming. It doesn’t really have a plugin ecosystem or scaffolding layer aimed at multi-artifact orchestration, forge workflows, or long-lived agent management. It’s much closer to a **smart, git-aware code editor + chat loop**.

But there *are* a few primitives that vaguely point in Rincon’s direction — just not assembled into a system.

---

## What Aider *does* offer (relevant to Rincon)

Think of these as **low-level building blocks**, not a framework.

### 1. Git-native workflow (closest overlap)

Aider:

* works inside a git repo
* stages and commits changes
* tracks history implicitly through commits

This is the strongest alignment.

Where Rincon goes further:

* branch lifecycle per artifact
* promotion to PR / issue updates
* cross-repo / forge orchestration

👉 Aider gives you **local state evolution**, Rincon gives you **global workflow**.

---

### 2. Persistent chat history (proto “memory”)

Aider maintains:

* `.aider.chat.history.md`

This is:

* append-only
* human-readable
* portable between sessions

This is *almost* an “agent memory” system, but:

* no indexing
* no summarization
* no structured state
* no notion of artifacts/tasks

👉 It’s a **raw log**, not a memory model.

Rincon can turn this into something meaningful by:

* scoping per artifact branch
* pairing it with a structured brief
* pruning or summarizing between wakeups

---

### 3. File-scoped context management

Aider strongly encourages:

* explicitly adding files to context
* relying on its repo map for background awareness

This is important because:

* it enforces bounded reasoning
* it avoids “load entire repo” anti-pattern

👉 This is very aligned with your **bounded-agent philosophy**.

But:

* no policy layer
* no enforcement beyond user discipline

Rincon can:

* decide which files are in scope
* inject that into Aider
* enforce limits per artifact

---

### 4. Modes (`/ask`, `/code`, `/architect`)

These are surprisingly powerful:

* `/ask` → reasoning only
* `/code` → editing
* `/architect` → plan + delegate

This is the closest thing Aider has to a **workflow abstraction**.

👉 This maps well to Rincon phases:

* plan
* implement
* verify

But:

* no persistence of phase
* no orchestration across runs
* no connection to external systems

---

### 5. Scripting mode (`--message`)

Aider can run non-interactively:

```sh
aider --message "Refactor X to Y"
```

This is critical because it lets Rincon:

* treat Aider as a subprocess
* control invocation deterministically
* integrate into a harness loop

👉 This is the main “integration surface.”

---

### 6. Conventions / read-only docs

Aider supports:

* `--read` files
* conventions documents

This is a subtle but important hook:

* lets you inject policy
* lets you stabilize behavior

👉 Rincon can use this to:

* enforce coding standards
* inject artifact briefs
* constrain behavior without modifying Aider

---

### 7. Repo map (implicit global awareness)

Aider builds a lightweight structural map of the repo.

This gives:

* cross-file awareness
* without loading everything

👉 This is a *nice primitive*, but:

* not controllable
* not queryable
* not part of a larger system

---

## What Aider does *not* have (and won’t give you)

This is the important part.

Aider does **not** provide:

### ❌ Artifact model

No concept of:

* issue
* PR
* task
* ticket
* workflow state

### ❌ Multi-step orchestration

No:

* wake/sleep cycle
* retries
* checkpoints
* “continue where you left off” (beyond raw chat log)

### ❌ External system integration

No:

* GitHub/GitLab APIs
* PR creation
* commenting
* labeling
* status updates

### ❌ Policy layer

No:

* “only edit these files”
* “must pass tests before commit”
* “don’t touch X”

### ❌ Structured memory

No:

* summaries
* embeddings
* task graphs
* state machines

### ❌ Plugin ecosystem (in the way you’re thinking)

There isn’t:

* a plugin API
* a task system
* a workflow DSL
* extension points for orchestration

---

## The key insight

Aider is not “halfway to Rincon.”

It’s **orthogonal**.

* Aider = *intelligent local editor*
* Rincon = *workflow + orchestration + forge boundary*

That’s why they compose cleanly.

---

## The best way to think about it

Aider gives you:

> “Given some files and a goal, produce good edits.”

Rincon adds:

> “Decide what the goal is, when to run, what context to provide, what to do with the result, and how it affects the outside world.”

---

## Where the overlap *almost* exists

These are the only areas where Aider “gestures” toward Rincon:

### 1. Chat history → primitive memory

You can treat it as:

* per-artifact transcript
* replayable context

But it’s not structured.

---

### 2. Architect mode → primitive planning

You can:

* separate planning from editing

But there’s no lifecycle.

---

### 3. Git commits → implicit checkpoints

Commits act as:

* durable state
* rollback points

But:

* no semantics beyond git

---

### 4. Scripting → harness entrypoint

You can:

* call Aider deterministically

But:

* no orchestration layer

---

## My blunt take

If Aider had:

* artifact awareness
* structured memory
* orchestration primitives
* plugin hooks

…it would *be* Rincon.

But it doesn’t — and that’s good.

Because:

> **You don’t have to fight it. You just harness it.**

---

## Practical conclusion

You should treat Aider as:

* a **replaceable component**
* a **pure function with side effects on a repo**
* a **bounded worker**

Not as:

* a framework
* a platform
* a system you extend

---

## The clean mental model

* Rincon decides:

  * when to wake
  * what artifact to work on
  * what files to expose
  * what success looks like

* Aider does:

  * read files
  * reason
  * edit
  * optionally commit

* Rincon then:

  * evaluates
  * verifies
  * updates the forge

That separation is exactly what your new architecture enables — and why Aider suddenly fits much better than it would have before.
