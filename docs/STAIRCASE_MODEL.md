# Staircase Model

Status: general planning note. This is a method for navigating an
unclear product or design space without pretending the final form is
already known.

This doc is intentionally not tied to any one current roadmap. It
describes how to think, plan, and move when the destination is real but
still partly hidden.

## The Core Image

We are climbing a staircase toward something higher and clearer.

But we do not know:

- how many stairs there are
- how high the staircase goes
- exactly what the top looks like
- whether the staircase is straight, turning, narrow, or broad

What we do know is:

- we are trying to go upward, not wander aimlessly
- each stair should leave us on firmer ground than before
- each new vantage point changes what we can see

So the work is not to define the summit in fake detail. The work is to
climb one real stair at a time.

## Comparison To Hill Climbing

There is a useful comparison here to hill-climbing algorithms and local
search.

In hill climbing, you:

- start from the current position
- evaluate nearby moves
- take a move that improves the objective
- repeat

The staircase model shares a family resemblance:

- start from the current vantage point
- evaluate nearby stairs
- take a stair that improves position, clarity, or traction
- repeat

But the staircase model is not identical to hill climbing.

### Where they are similar

- both are iterative
- both are local rather than fully omniscient
- both accept that you do not have a global map
- both rely on feedback from the current position

### Where they differ

Hill climbing usually assumes:

- a reasonably well-defined objective function
- comparability between nearby moves
- a local neighborhood of candidate moves

The staircase model usually operates under messier conditions:

- the objective is partly known, partly felt, and still being clarified
- some gains are epistemic, not just output gains
- a step may be valuable because it reveals the landscape, not because it
  immediately improves the artifact
- the set of neighboring moves is often socially or technically
  constructed, not mathematically given

So the staircase model is better understood as:

- human-guided local search under uncertainty

not:

- pure optimization over a fixed search space

## Research Insights Worth Borrowing

We do not need to rename the model to gain leverage from existing ideas.
But several local-search insights are useful.

### 1. Local maxima are real

Hill climbing can get stuck on a local maximum: a point where every
small move looks worse even though a much better region exists elsewhere.

Applied to planning, this means:

- some local improvements may trap us in a cramped or overfitted design
- "the next obvious step" is not always the best step

Practical implication:

- occasionally test whether we are optimizing a dead-end
- keep one or two non-default candidate stairs visible

### 2. Plateaus matter

Local search often hits flat regions where many moves look equivalent or
uninformative.

Applied here:

- a team can keep shipping work without learning much
- the system appears active but perspective does not improve

Practical implication:

- prefer stairs rich in feedback
- if several steps seem equally plausible, choose the one most likely to
  reveal hidden structure

### 3. Ridges are awkward

In search theory, a ridge is a path where improvement exists, but not in
the simplest apparent direction.

Applied here:

- the right move may initially look sideways or even temporarily
  regressive
- sometimes a support stair is needed before the "real" stair

Practical implication:

- allow enabling stairs that improve truthfulness, observability, or
  controllability even if they do not look like direct product progress

### 4. Exploration vs exploitation is a real tradeoff

Search methods often balance:

- exploitation: improve what already looks promising
- exploration: test alternatives that may open better regions

Applied here:

- too much exploitation creates narrowness
- too much exploration creates drift

Practical implication:

- most stairs should exploit
- some stairs should deliberately explore
- exploration should be bounded and explicit

### 5. Restarts can be healthy

Some search methods use random restarts or broader resets when trapped.

Applied here, a "restart" does not mean chaos. It means:

- reconsider the framing
- revisit assumptions
- choose a different entry point into the problem

Practical implication:

- if several stairs produce little new understanding, the next stair may
  need to be a reframing stair rather than another incremental one

## Should We Reframe The Staircase?

Probably not fully.

The staircase metaphor still has advantages over importing a research
term wholesale:

- it stays human-readable
- it preserves aspiration, not just optimization
- it naturally includes vantage points and re-interpretation
- it works well for collaborative product and engineering planning

But we can sharpen the bespoke model by explicitly borrowing a few
disciplines from local search.

## A Stronger Version Of The Staircase

The staircase becomes stronger if we treat it as:

- directional local search
- with explicit learning goals
- with periodic reframing
- and with protection against local maxima, plateaus, and dead-end
  optimization

In practice, that means:

- choose stairs that improve both the system and our understanding
- keep one alternate route in view
- watch for false progress on plateaus
- allow sideways stairs when they increase leverage
- permit reframing when the current ascent stops teaching us much

## What The Staircase Model Rejects

This model rejects two common planning errors.

### 1. Fake certainty

Do not describe the summit in elaborate detail when it is not yet
visible. That produces brittle plans and false confidence.

### 2. Aimless iteration

Do not treat every step as equally good. The staircase has direction.
Each stair should be chosen because it improves position, clarity, or
traction.

## What We Need At Any Given Time

At every point on the staircase, we need three things.

### 1. What we know

This includes:

- facts already established
- constraints we have discovered
- working mechanisms we can trust
- failed paths or misleading assumptions we should not repeat

### 2. What we want

This includes:

- the values we are trying to preserve
- the user experience we want to create
- the qualities we want more of
- the costs, risks, and complexity we want less of

### 3. What the next few stairs probably are

We usually do not know the whole staircase. But we should usually be
able to name:

- the current stair
- the next likely stair
- one or two plausible stairs after that

That is enough. More than that is often invention.

## A Stair Is A Real Gain

A stair is not just "something to do next."

A stair should do at least one of these:

- prove a concrete thing
- remove a specific uncertainty
- strengthen a real workflow
- expose a hidden dependency
- narrow the design space
- improve truthfulness between the system and reality

A stair should leave us with more than motion. It should leave us with a
better position.

## Every Stair Changes The View

Once a stair is climbed, we do not merely continue the old plan.

We stop and re-integrate:

- what we learned
- what changed
- what no longer matters
- what matters more than we thought
- what new path now looks plausible

This is the heart of the model.

The staircase is not:

- decide everything up front
- then execute blindly

It is:

- climb
- look again
- revise honestly
- choose the next stair from the new vantage point

## The Planning Loop

The staircase model implies a recurring loop.

### 1. Summarize the current vantage point

Write down:

- what is now true
- what remains unclear
- what tensions or tradeoffs have appeared

### 2. Name the current stair

Make the next move concrete and evaluable.

It should be possible to say:

- what we are trying to prove
- how we will judge it
- what counts as success, partial success, or failure

### 3. Keep the next few stairs visible

Not fixed. Visible.

This gives direction without freezing the future.

### 4. Climb the stair

Actually do the work. Avoid replacing progress with only planning.

### 5. Re-integrate from the new vantage point

After the stair is climbed:

- update what we know
- update what we want, if needed
- delete stale guesses
- redraw the next few stairs

## The Role Of Desire

This model is not only about constraints and facts.

It also protects desire.

We should keep track of:

- what kind of system we want to be building
- what feels elegant, honest, or alive
- what forms of complexity feel worth paying for
- what forms of polish or power are part of the real aspiration

Otherwise the staircase can collapse into local optimization with no
spirit.

The point is not to suppress desire until the end. The point is to keep
desire in dialogue with reality.

## The Role Of Reality

Reality has veto power.

If a stair reveals:

- hidden complexity
- false assumptions
- mismatch with real usage
- mismatch with the environment
- mismatch with the desired experience

then the plan must change.

This is not failure. This is the staircase doing its job.

## Good Stair Characteristics

A good stair is:

- concrete
- cheap enough to attempt
- rich in feedback
- narrow enough to judge
- meaningful enough to change what we know

A bad stair is:

- too broad to evaluate
- mostly speculative
- disconnected from real usage
- chosen only because it sounds impressive
- likely to create a lot of surface area without improving clarity

## What To Preserve In Documentation

The documentation around a staircase should preserve:

- the current vantage point
- the current stair
- the next few likely stairs
- the history of meaningful re-orientations

It should not try to preserve every obsolete guess.

The staircase doc should remain alive by deleting stale futures and
promoting the newly relevant ones.

## A Useful Default Question Set

When standing on any stair, ask:

1. What do we now know that we did not know before?
2. What do we still want, unchanged?
3. What desire has sharpened or softened?
4. What false simplification has been exposed?
5. What is now clearly the next stair?
6. What one or two stairs after that look plausible?
7. What tempting stairs should we avoid for now?

## The Point

The point of the staircase model is not to avoid ambition.

It is to make ambition navigable under uncertainty.

We aim upward. We summarize what we know and what we want. We make the
next stair clear. We summit one stair at a time. And from each new
vantage point, we re-integrate our perspective and redraw the next few
stairs honestly.
