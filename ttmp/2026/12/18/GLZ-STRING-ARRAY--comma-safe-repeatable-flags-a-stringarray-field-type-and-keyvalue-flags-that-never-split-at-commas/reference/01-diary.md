---
Title: Diary
Ticket: GLZ-STRING-ARRAY
Status: active
Topics:
    - glazed
    - cli
    - cobra
    - parameters
    - parsing
    - backwards-compatibility
DocType: reference
Intent: long-term
Owners:
    - manuel
RelatedFiles: []
ExternalSources: []
Summary: Chronological record of GLZ-STRING-ARRAY (a stringArray field type and keyValue flags that never split at commas).
LastUpdated: 2026-12-18T20:44:36.076250824-05:00
WhatFor: How the change was investigated, decided, built and verified.
WhenToUse: Reviewing the PR or resuming the work.
---

# Diary

## Goal

Record the investigation, the decisions, the implementation and the verification of GLZ-STRING-ARRAY: glazed flags that never split free text at commas.

## Step 1: Investigation, the pflag probe and the design

The work started in SLOP3-055 (slop-computer), whose persona runs showed a coding agent repeatedly refused by Tap's `--set` and `--field` flags whenever a value contained a comma. I traced the split from Tap's verb declarations to glazed's flag registration, probed pflag directly to see exactly what a `StringSlice` and a `StringArray` do with commas and quotes, and found every other place in glazed that splits or re-joins list values: the env source, `GatherFlagsFromStringList`, the logging section's direct `GetStringSlice` call, alias creation and cliopatra rendering. The design doc records the decision: a new `stringArray` type, `keyValue` registered as a `StringArray`, and `stringList` unchanged.

### Prompt Context
**User prompt (verbatim):** "do you think we should improve the syntax for --set and --field in glazed?" then "i guess they use foo=bla?" then, after my proposal, "ok, do it, and open a PR." and "create a docmgr ticket + design doc, then implement with a diary as usual, then open the PR and write a detailed report for the vault when done." Later: "make sure to prpoerly update all the docs and examples and such in glazed"
**Assistant interpretation:** Make glazed's repeatable flags safe for free text: a `stringArray` type that never splits at commas, and `keyValue` flags with one pair per occurrence; ticket, design doc, diary, tests, docs and examples, a PR, then a vault report.
**Inferred user intent:** The Tap CLI (and any glazed program) can take prose in key=value flags, so agents stop losing commands to a parser quirk.
**Commit (code):** (none yet; this step is investigation and the design doc)

### What I did
- Read `pkg/cmds/fields/field-type.go`, `cobra.go` (`AddFieldsToCobraCommand`, `GatherFlagsFromCobraCommand`, `GenerateUseString`), `parse.go` (`ParseField`, `splitKeyValueArgument`), `definitions.go`, `render.go`, `strings.go`, `gather-arguments.go`, `field-value.go`, `pkg/cmds/sources/update.go`, `pkg/cmds/json-schema.go`, `pkg/lua/lua.go`, `pkg/codegen/glazed.go`, `pkg/cmds/logging/{section,init,init-early}.go`, `pkg/cli/cobra.go`, `pkg/cli/cliopatra/program.go`.
- Checked go-go-goja's jsverbs (`pkg/jsverbs/command.go`, `glazedFieldType`): `"keyvalue"` already maps to `fields.TypeKeyValue`; `"stringarray"` will need a line.
- Probed pflag with a throwaway test (deleted afterwards):

```go
fs.StringSlice("set", nil, ""); fs.Parse(args); fs.GetStringSlice("set")
fs2.StringArray("set", nil, ""); fs2.Parse(args); fs2.GetStringArray("set")
```

- Wrote the design doc, `design-doc/01-stringarray-and-comma-safe-keyvalue-design-and-implementation-guide.md`; created the tasks.

### Why
- A type rather than a per-field option: YAML command files, JSON schema and jsverbs already choose parsing behaviour by type name.
- `keyValue` changed as well as `stringArray` added: a key-value type whose values cannot contain a comma has the same defect.

### What worked
- The probe settled the behaviour exactly:

```
["--set" "text=a join, faster"]        StringSlice -> ["text=a join" " faster"]        StringArray -> ["text=a join, faster"]
["--set" "\"text=a join, faster\""]    StringSlice -> ["text=a join, faster"]          StringArray -> ["\"text=a join, faster\""]
["--set" "text=\"a join, faster\""]    StringSlice -> [] (err invalid argument "text=\"a join, faster\"" for "--set" flag: parse error on line 1, column 6: bare " in non-quoted-field)
["--set" "say \"hi\""]                 StringSlice -> [] (err … column 5: bare " in non-quoted-field)   StringArray -> ["say \"hi\""]
["--set" "a=1" "--set" "b=2"]          both -> ["a=1" "b=2"]
["--set" ""]                           both -> []
```

### What didn't work
- No failures in this step.

### What I learned
- The defect is worse than commas: a `StringSlice` rejects any value with a double quote after its first character (`bare " in non-quoted-field`).
- The logging section reads `--log-area` with `cmd.Flags().GetStringSlice` (`init.go`), bypassing glazed's gathering; pflag refuses to read a `StringArray` flag that way, so the logging code must change with the flag.
- `logging-section.md` documents `--log-area app.view=debug,app.db=warn` (one flag, several pairs). `ParseAreaOverrides` splits at commas itself, so that form can keep working for log areas, where a value never contains a comma.
- `create-alias` stores each flag as one string (`flag.Value.String()` for unknown kinds, which for a `StringArray` is `[a,b]` and does not round-trip), and cliopatra renders a list as one comma-joined argument.

### What was tricky to build
- Finding every place that turns text into a list: the split is not only in pflag; the env source and `GatherFlagsFromStringList` split list values at commas on their own (`IsList()`), and two places turn lists back into one string (aliases, cliopatra).

### What warrants a second pair of eyes
- The `keyValue` behaviour change for one occurrence carrying several pairs, and the decision to keep the env source splitting `keyValue` at commas.

### What should be done in the future
- go-go-goja jsverbs: map `"stringarray"`; slop: bump; Tap: declare `--set`, `--field`, `--param` as `stringArray`.

### Code review instructions
- Start with the design doc, sections 4 (decision), 5 (behaviour per source) and 7 (compatibility).

### Technical details
- pflag `StringSlice.Set` reads its argument with `encoding/csv`; `StringArray.Set` appends the argument unchanged.
