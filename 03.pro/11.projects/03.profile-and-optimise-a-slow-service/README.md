# Project: Profile and optimise a slow service

> **Level:** Advanced · **Reading time:** ~45 min (plus building it) · **Status:** ready · **Requires:** Go 1.26+
>
> Part of [03.pro](../../README.md) › [11.projects](../README.md)

## Goal

Take a correct but slow HTTP log-analysis service and make it 42x faster (96x under load) without changing a single result, proving every step with benchmarks, benchstat and pprof.

## Read the full project

The complete spec, design, step-by-step milestones, all the code with tests, sample runs, edge cases and stretch goals are in the topic README: **[Project 3: Profile and optimise a slow service](../README.md#project-3-profile-and-optimise-a-slow-service)**. Every line of code there was built and tested with Go 1.27.5, including `go test -race` and short fuzzing runs.

## What is in the walkthrough

- Spec
- What you will practise
- Milestone 1: module and the shared types
- Milestone 2: the naive service, and tests that pin its behaviour
- Milestone 3: a benchmark that represents real work
- Milestone 4: CPU profile, step 1: compile the regular expressions once
- Milestone 5: memory profile, step 2: stop allocating per line
- Milestone 6: step 3: stream the input
- Milestone 7: parallel benchmark and the mutex profile, step 4: remove the global lock
- Milestone 8: allocations per line, step 5: map keys from bytes
- Milestone 9: the service, live profiling and a load test
- Milestone 10: profile-guided optimisation (PGO), measured honestly
- Edge cases handled
- Stretch goals

## Prerequisites

- Finish the earlier topics in [03.pro](../../README.md).
- Read [How to work through a project](../README.md#how-to-work-through-a-project) first.

---

[← Interpreter for a tiny language](../02.interpreter-for-a-tiny-language/README.md) | [↑ Projects](../README.md) | [Big-O and complexity →](../../../04.dsa/01.foundations/01.big-o-and-complexity/README.md)
