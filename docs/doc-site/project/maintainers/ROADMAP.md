---
title: "Roadmap"
description: "Let's share our plans."
weight: 5
---

[History of releases](./ROADMAP-2025-2026.md)

## What's next with this project?

{{< mermaid align="center" zoom="true" >}}
timeline
    title Planned releases
    section Q1 2027
    ⏳ v2.9.2 (Jan 2027) :
                    : bug fixes, catch up with upstream backlog
    ⏳ v2.10.0 (Jan 2027) :
                    : minor behavior changes (async tests, yaml/v4, JSONEq)
                    : PanicsWithErrorIs
    ⏳ v2.11.0 (Feb 2027) :
                    : URLEq
                    : http request helpers (tentative)
    ⏳ v2.12.0 (March 2027) :
                    : go1.27+ required
    section Q2 2027
    ⏳ v2.13.0 (April 2027) : (tentative)
                    : revive test suites
{{< /mermaid >}}

### What won't come anytime soon

* mocks: we use [mockery](https://github.com/vektra/mockery) and prefer the simpler `matryer` mocking-style.
  testify-style mocks are thus not going to be supported anytime soon.

## Upstream Tracking

We actively monitor [github.com/stretchr/testify](https://github.com/stretchr/testify) for updates, new issues, and proposals.

**Review frequency**: Quarterly (last review: December 2026, next review: March 2027)

The [Upstream Tracking](../../usage/TRACKING.md) page lists every upstream PR and issue we have processed, with our decision and up-to-date counts.
