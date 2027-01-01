---
id: ADR-0431
title: "flai's code is divided into domains inside one Go module and one binary: imports go one way, an entry point only reads its input and prints, and a split is kept only if it moves its target measure"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
topics: [cli, flai, testing, architecture]
---

# ADR-0431 flai's code is divided into domains inside one Go module and one binary: imports go one way, an entry point only reads its input and prints, and a split is kept only if it moves its target measure

## Context

flai's Go code is one module of 90 packages. Two of them, `flai/internal/serve` and `flai/cmd`, hold over 200,000 of its lines with their tests. Go tests a package as one unit, so a story that changes one concern of `serve` runs the tests of all of them. Of the 170 stories accepted from 2026-12-04 to 2026-12-31 that changed the module, 90 changed `serve` and 120 changed `cmd`.

The operator asked on 2026-12-31 whether dividing the system into discrete units, as services are, would shorten test runs and cycle time. E-0048 answers with a division by domain inside the one binary. This decision settles what the division is, so that each split need not. The packages, the figures, and the proposed splits are in [code-domains.md](../system/code-domains.md) and `flai/domains.yaml`.

## Decision

flai's Go code is divided into domains inside one Go module and one binary, imports between them go one way, and a split of a package is kept only if it moves the measure it named.

1. **Domains, in one Go module and one binary.** Each package under `flai/` is in exactly one domain, a group of packages with one concern. `flai/domains.yaml` holds the domains, their packages, and which domains each may import. flai stays one module, and `flai` one binary on one host whose files are the only state.
2. **Imports go one way.** The domains stand in order, and a domain imports only domains listed before it, those it names under `may_import`. An import that breaks this is a listed exception with its reason, or a fault. An exception goes when nothing uses it. Test files are judged by the same rule, and an exception may be for them alone.
3. **An entry point is thin, and no other domain imports it, but for a listed exception.** The entry points are the programs' `main` packages, `flai/cmd`, and `flai/internal/mcpserver`. An entry point may read flags, a tool's input, and the environment, ask the person at the terminal, fill in the options of a domain, call it, and turn its answer into words, an exit code, or JSON. A rule of the project, a write to its files or to git, and an order of steps that must hold belong to a domain. An entry point's tests check what it reads and what it prints. The tests of a behaviour are in the domain that holds it.
4. **Each new boundary names the test that covers it.** A split says which test fails when the two sides no longer agree, and adds that test if none does.
5. **A split has a target and is kept only if it moves it.** Before the split, `code-domains.md` names the measure, its figure, and the target. The split's story measures again with the same command and writes the figure beside it. A difference smaller than two runs of the same tree show is no movement. When the target is missed, the split is undone, unless the operator decides on a thread to keep it for another reason, which the document then gives.
6. **A split moves code and changes no behaviour.** Each test function of the moved code still exists and passes. A fix found on the way is another story's.

A domain is a rule for imports. It does not say which tests a change runs. [ADR-0411](0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md) still says that for the close-out. A later decision may let the selection follow the imports or the domains, and it then refines both.

## Consequences

- An author sees where new code goes and what it may use. A check can read the file and fail a change that breaks the rule.
- Splits are judged by figures, so some that read well are not made. `code-domains.md` already proposes dropping those whose saving is under the noise of the runs.
- Go refuses an import cycle between packages, but not a wrong direction. The file is needed as well, and has to be kept: a new package without a domain is a fault.
- Moving files makes conflicts for each open story that changes them, so a split lands while no such story is in progress.
- The entry points hold more than this allows today. Nothing requires them to be cleaned at once: each split takes out its part, and new code follows the rule.

## Alternatives considered

- **Separate services.** Each would need an interface over a network or a socket, versions that agree, and its own start and recovery, on one host with one user. The gain is tests that need not run, which packages give without any of it.
- **Separate Go modules.** Each needs a version or a `replace` line, and a change across two needs two steps. Go already compiles and tests per package, so a module saves no test. It would have a reason if a part were released apart or needed other dependencies.
- **Splitting by file size.** It moves lines without reducing what imports what. The parts would still change together and be tested together.
- **No division, and quicker tests alone.** A few slow tests cost more than several of the splits save, and making them quick comes first. It does not help a story that changes one command and runs the tests of every other.
