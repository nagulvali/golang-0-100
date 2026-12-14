# Project: Concurrent web crawler

> **Level:** Intermediate · **Reading time:** ~45 min (plus building it) · **Status:** ready · **Requires:** Go 1.26+
>
> Part of [02.advanced](../../README.md) › [10.projects](../README.md)

## Goal

A bounded crawler with worker pools, rate limits and context cancellation.

## Read the full project

The complete spec, design, step-by-step milestones, all the code with tests, sample runs, edge cases and stretch goals are in the topic README: **[Project 1: Concurrent web crawler](../README.md#project-1-concurrent-web-crawler)**. Every line of code there was built and tested with Go 1.27.5, including `go test -race`.

## What is in the walkthrough

- Spec
- What you will practise
- Milestone 1: set up the module
- Milestone 2: finding links in a page
- Milestone 3: fetching a page behind an interface
- Milestone 4: a rate limiter
- Milestone 5: the concurrent crawl
- Milestone 6: testing the concurrent part
- Milestone 7: the command
- Milestone 8: try it on a safe site
- Edge cases handled
- Stretch goals

## Prerequisites

- Finish the earlier topics in [02.advanced](../../README.md).
- Read [How to work through a project](../README.md#how-to-work-through-a-project) first.

---

[← unique and weak](../../09.standard-library/24.unique-and-weak/README.md) | [↑ Projects](../README.md) | [File sync tool →](../02.file-sync-tool/README.md)
