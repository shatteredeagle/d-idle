---
status: accepted, partly superseded by 0015 (container deferred until Gate A passes; native dev path stands); end goal amended by 0032 (stand-alone app per OS, the container is a second packaging); container deferral lifted for the tester build by 0017 D3; the no Windows-native port line superseded by 0032 D2
date: 2026-10-29
decision-makers: user (decisions made in conversation), coordinator
---
# 0001: The end goal is a container; native on the worker host stays the dev path

## Context and Problem Statement

We need one supported way for other people to run D.idle on Linux, NAS and Windows or Intel Mac, while agents still need fast iteration without container rebuilds.

## Considered Options

* Container only
* Native only
* Container as product, native as dev mode

## Decision Outcome

Container as product, native on the worker host as an internal dev mode. No native-only user features; new runtime behaviour must work in the container (explicit mounts only). The container is verified with the same stamped binaries after the 24 h soak, by a non-agent. No Windows-native port.

## Consequences

Wine container work was later paused by ADR 0002.

## Sources

decisions.md 2026-10-29
