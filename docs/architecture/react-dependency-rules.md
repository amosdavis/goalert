# React Dependency Rules

The React half of the structural view (V1). [dependency-rules.md](dependency-rules.md)
answers *may this Go package import that one?* for the module; this answers the
same question for `web/src/app`, which [viewpoints.md](viewpoints.md) recorded as
gap **G3** — "the React tree has no declared module rule, so C10 is half
answered."

G3 is now closed: the rule below is declared here and checked by
[`reactlayers_test.go`](reactlayers_test.go), so a drift is a failing test
rather than a review comment.

## The rule

`web/src/app` has 37 top-level entries and no history of a stated rule, so the
rule is stated in the one direction that actually buys something:

```
   core      cross-cutting kit.  May import core.        Imported by anything.
   feature   a user-facing area. May import core + any feature.
   outer     the composition root and the dev harness.  May import anything.
```

An import is allowed when the target's rank is **less than or equal to** the
importer's, where `core` < `feature` < `outer`. Features may import each other,
deliberately — `alerts` reaches into `escalation-policies` and `services`, and
forcing an interface per edge would be churn. The constraint that matters is the
other one: **the kit may not know about a feature.** That is what stops `ui`,
`util` and `lists` becoming schedule-aware every time a schedule feature ships.

Sub-directories inherit the layer of the top-level entry that contains them, as
in the Go table.

## The layers

| Layer | Top-level entries under `web/src/app` |
| --- | --- |
| **core** | `actions` · `config` · `details` · `dialogs` · `documentation` · `editor` · `env.ts` · `error-pages` · `forms` · `icons` · `links` · `lists` · `loading` · `reducers` · `selection` · `styles` · `theme` · `ui` · `util` · `worker` |
| **feature** | `admin` · `alerts` · `escalation-policies` · `localdev` · `public` · `rotations` · `schedules` · `services` · `users` · `wizard` |
| **outer** | `apollo.js` · `index.tsx` · `main` · `NewVersionCheck.tsx` · `reduxStore.ts` · `storybook` · `urql.ts` |

`storybook` is `outer`, not `feature`: it is the dev harness, and the `.stories.tsx`
files beside a component are that component's tests.

## Deviations

Five imports break the rule. Each is a finding with a disposition, per
42020 7.4.4 h), and each is encoded in
[`reactlayers_test.go`](reactlayers_test.go) — a sixth fails the build, and
deleting one of these makes the test fail until the entry is removed.

| # | From | To | Files | Why it happens | Disposition |
| --- | --- | --- | --- | --- | --- |
| RD1 | `util` | `schedules` | `util/calendar/Calendar.tsx:15`, `util/calendar/CalendarEventWrapper.tsx:10,13,14` | The shared calendar renders a schedule override: it imports `OverrideDialogContext` from `schedules/ScheduleDetails` and the override edit/delete dialogs. | **Accept, move later.** `util/calendar` is a schedule-specific component that happens to live in the kit. Promote it to `schedules/calendar` (or to a feature) and RD1 disappears with no interface needed — the same shape as Go deviations D1, D2 and D4: *a component that belongs one layer outside sits one layer inside.* |
| RD2 | `dialogs` | `main` | `dialogs/FormDialog.jsx:16` | `FormDialog` wraps its children in `main/ErrorBoundary`. | **Accept, misfiled.** `ErrorBoundary` is cross-cutting and belongs in `core`; moving it out of `main` removes the deviation with an import-path change and no behaviour change. This is the React analogue of Go deviation D4. |

Both deviations are the same finding the Go table already records: **the layer
boundary is right, the file is on the wrong side of it.** Neither needs a port.

## Checking it

    go test ./docs/architecture/

That runs the Go and React gates together. The React test walks every source
file under `web/src/app`, resolves each relative import to a top-level entry,
and fails on:

- a `core` file importing a `feature` or `outer` entry that is not a listed
  deviation;
- a top-level entry on disk that no layer declares (a new directory must choose
  a layer, in the change set that adds it);
- a declared entry that is no longer on disk.

### Known limits

- **`.stories.tsx` and `.test.tsx` are exempt**, mirroring Go gap G4: a story or
  a test sits at the outer edge, so `selection/DestinationSearchSelect.stories.tsx`
  importing `storybook/graphql` is not drift.
- **Static imports only.** A component rendered through a registry, or reached by
  a lazy import whose specifier is computed at runtime, is invisible here — the
  same limit the Go gate records.
- **Layer membership is prose here and code in the test.** The test's copy is the
  one that runs; this table cites it. The Go table has the same duplication and
  the same justification: the test cannot read prose, so the test wins.
- **`reactSkipRe` exempts whole file kinds**, so a mis-named story file would be
  silently skipped. Cheap to get wrong, cheap to notice.
