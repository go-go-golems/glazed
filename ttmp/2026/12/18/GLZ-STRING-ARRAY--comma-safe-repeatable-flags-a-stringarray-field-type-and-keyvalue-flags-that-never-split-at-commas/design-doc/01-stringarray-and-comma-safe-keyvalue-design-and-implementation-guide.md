---
Title: 'stringArray and comma-safe keyValue: design and implementation guide'
Ticket: GLZ-STRING-ARRAY
Status: active
Topics:
    - glazed
    - cli
    - cobra
    - parameters
    - parsing
    - backwards-compatibility
DocType: design-doc
Intent: long-term
Owners:
    - manuel
RelatedFiles:
    - Path: repo://pkg/cli/cobra.go
      Note: create-alias serializes each flag to one string
    - Path: repo://pkg/cmds/fields/cobra.go
      Note: registers each field as a pflag flag and gathers it back; the StringSlice/StringArray choice
    - Path: repo://pkg/cmds/fields/field-type.go
      Note: the Type constants and their classification methods (IsList, SplitsAtCommas)
    - Path: repo://pkg/cmds/fields/strings.go
      Note: GatherFlagsFromStringList, a second flag parser that splits list values at commas
    - Path: repo://pkg/cmds/logging/init.go
      Note: reads --log-area straight from cobra; must follow the flag's new kind
    - Path: repo://pkg/cmds/sources/update.go
      Note: the env source, which splits list-like env values at commas
ExternalSources: []
Summary: Add a stringArray field type whose flag never splits at commas, and make keyValue flags take exactly one pair per occurrence, so that free-text values with commas or quotes survive the command line.
LastUpdated: 2026-12-18T20:44:35.862613087-05:00
WhatFor: For whoever implements or reviews the change, and for anyone who later wonders why glazed has both stringList and stringArray.
WhenToUse: Before changing how list or key-value fields are registered, gathered, parsed or rendered.
---

# stringArray and comma-safe keyValue: design and implementation guide

## 1. Summary

A glazed `stringList` flag splits every value it receives at commas, and so does a `keyValue` flag. That is convenient for lists of names (`--fields a,b,c`) and wrong for free text. A program that declares `--set key=value` as a `stringList` cannot accept `--set note="switched to a join, faster"`: the flag hands the program two values, `note=switched to a join` and ` faster`, and the second one is not a pair. A double quote anywhere but at the start of a value is worse: the flag rejects it with a CSV parse error.

This change adds one field type and changes one:

- **`stringArray`** (new): a list of strings in which each occurrence of the flag is exactly one value. Commas and quotes are ordinary characters. Everywhere except the command line it behaves like `stringList`: it parses to `[]string`, has the same JSON schema, and decodes into the same Go types.
- **`keyValue`** (changed): each occurrence of the flag is exactly one `key=value` (or `key:value`) pair. `--labels a:1,b:2` used to give two pairs; it now gives one pair whose value is `1,b:2`. Repeat the flag instead: `--labels a:1 --labels b:2`.

`stringList` is unchanged and keeps splitting at commas.

## 2. Background: how a flag value travels

A reader new to glazed needs one picture first. A field is declared once, as a `fields.Definition`. glazed turns it into a pflag flag on the cobra command, reads the flag back after cobra has parsed the command line, and parses the raw strings into the field's Go value.

```
 declaration                       command line                      the program
 ───────────                       ────────────                      ───────────
 fields.New("set",                 --set 'note=a, b'
   fields.TypeStringList)          --set 'n=1'
        │                                │
        ▼                                ▼
 AddFieldsToCobraCommand ──► pflag flag "set"  ──Set(v) per occurrence──►  []string
 (cobra.go)                  StringSlice: v is a CSV record, split at commas
                             StringArray: v is appended whole
                                         │
                                         ▼
                             GatherFlagsFromCobraCommand (cobra.go)
                             GetStringSlice / GetStringArray
                                         │
                                         ▼
                             Definition.ParseField([]string) (parse.go)
                             stringList/stringArray → []string
                             keyValue → map[string]string (each item split at the first = or :)
                                         │
                                         ▼
                             FieldValues ──► DecodeSectionInto(&settings) ──► settings.Set
```

The split happens in the middle box, inside pflag, before glazed sees the value. pflag has two kinds of repeatable string flag:

| pflag kind | what `Set(v)` does with one occurrence | `--set 'note=a, b'` gives |
|---|---|---|
| `StringSlice` | reads `v` as one CSV record and appends every field | `["note=a", " b"]` |
| `StringArray` | appends `v` unchanged | `["note=a, b"]` |

glazed registers `stringList`, `choiceList`, `keyValue` and the `…FromFiles` types as `StringSlice` (`pkg/cmds/fields/cobra.go`, `AddFieldsToCobraCommand`). Before this change nothing in glazed registered a `StringArray`.

The command line is not the only source. The same field can be filled from the environment, from a config file, from a default, from a positional argument, or through `GatherFlagsFromStringList` (a small flag parser for argument lists that never pass through cobra). Each source has its own rule for turning text into a list; section 5 goes through them.

## 3. The problem, with evidence

The defect surfaced in SLOP3-055, persona runs in which a coding agent used Tap, a slop app whose CLI verbs are declared through go-go-goja's jsverbs and parsed by glazed. Tap declares three key-value flags as `stringList` and splits each value at `=` itself:

- `push --set key=value` (`apps/tap/verbs/index.js:49` in the slop repository),
- `describe --field name=note` (`index.js:146`),
- `board … --param name=value` (`index.js:198`).

The agent wrote ordinary prose into these flags and was refused:

```
$ slop tap $S push og.note --set text="switched to a join, faster"
error: Error: --set takes key=value (dots make nested keys: mm.zone=Normal):  faster

$ slop tap $S describe pantry.request --field 'route=route pattern such as /items, /orders'
error: Error: --field takes name=note
```

All three pilot runs hit it, and most round-1 runs did: one run had 13 `--field` values refused, others 4 to 7. The error names only the fragment after the comma, so the agent could not see what had gone wrong; it worked around the defect by removing commas or by calling `describe` once per field.

A probe against pflag (diary, step 1) shows the whole behaviour of a `StringSlice`:

| one occurrence | StringSlice | StringArray |
|---|---|---|
| `text=a join, faster` | `["text=a join", " faster"]` | `["text=a join, faster"]` |
| `"text=a join, faster"` (CSV-quoted) | `["text=a join, faster"]` | `["\"text=a join, faster\""]` |
| `text="a join, faster"` | error: `bare " in non-quoted-field` | `["text=\"a join, faster\""]` |
| `say "hi"` | error: `bare " in non-quoted-field` | `["say \"hi\""]` |
| `--set a=1 --set b=2` | `["a=1", "b=2"]` | `["a=1", "b=2"]` |
| `""` (empty) | `[]` | `[]` |

The only way through today is CSV-quoting the whole value (`--set '"text=a, b"'`), which neither a user nor an agent would guess, and a value that contains a double quote after its first character cannot be passed at all.

## 4. The decision

1. Add `fields.TypeStringArray = "stringArray"`. Register it as a pflag `StringArray`, read it back with `GetStringArray`, and treat it like `stringList` everywhere else (parsing, defaults, decoding, JSON schema, help rendering, Lua, codegen, positional arguments).
2. Register `fields.TypeKeyValue` as a pflag `StringArray` too, and read it with `GetStringArray`. Splitting one pair is unchanged (`splitKeyValueArgument`: the first `=`, else the first `:`).
3. Add `Type.SplitsAtCommas()`: true for the list types whose one value may hold several items separated by commas (`stringList`, `intList`, `floatList`, `choiceList`, the `…FromFile(s)` list types), false for `stringArray` and `keyValue`. The two parsers outside cobra (`GatherFlagsFromStringList` and the env source) consult it instead of `IsList()` when they decide whether to split.
4. Keep `stringList` as it is.

The change is deliberately two-sided. `stringArray` gives programs that parse their own `key=value` syntax (Tap supports dotted keys and JSON values) a flag that delivers each occurrence intact. The `keyValue` change fixes the same defect for programs that let glazed parse the pairs; a `keyValue` that keeps splitting at commas is a type whose values cannot contain a comma.

## 5. Behaviour per input source

| source | `stringList` (unchanged) | `stringArray` (new) | `keyValue` (changed) |
|---|---|---|---|
| cobra flag | `StringSlice`: each occurrence is a CSV record | `StringArray`: each occurrence is one value | `StringArray`: each occurrence is one pair (was `StringSlice`) |
| positional argument (last, unbounded) | each argument is one value | each argument is one value | not allowed as an argument |
| `GatherFlagsFromStringList` (`strings.go`) | `--x a,b` and `--x=[a,b]` split at commas | one value per occurrence, no split | one pair per occurrence, no split (was split) |
| env (`sources/update.go`) | `A,B` split at commas, optional `[…]` | a JSON array (`["a, b","c"]`) if the value is one; otherwise the whole value is one item | unchanged: split at commas (an env var cannot repeat; 7.3) |
| config file / YAML | a YAML list | a YAML list | a YAML map |
| default (`fields.WithDefault`) | `[]string` | `[]string` | `map[string]string` |
| `create-alias` (`pkg/cli/cobra.go`) | joined with commas, re-split on use | one value stored as is; more than one is an error | as `stringArray`, one pair |
| cliopatra rendering (`pkg/cli/cliopatra/program.go`) | one `--x a,b` | one `--x v` per value | one `--x k:v` per pair |

The env rule for `stringArray` needs a word. An environment variable holds one string and cannot repeat, so a list needs some encoding. Splitting at commas would bring back the defect this type exists to avoid; a JSON array is unambiguous and is what a program that writes the variable would produce. A value that is not a JSON array is one item, so `APP_NOTE="a, b"` gives `["a, b"]`.

## 6. API changes

```go
// pkg/cmds/fields/field-type.go
const TypeStringArray Type = "stringArray"

// IsList now includes TypeStringArray.

// SplitsAtCommas reports whether one textual value of this type may carry several
// items separated by commas (--names a,b). stringArray and keyValue never split:
// each value is exactly one item, so it may contain commas and quotes.
func (p Type) SplitsAtCommas() bool

// pkg/cmds/fields/render.go
// RenderValues renders a value as the strings that reproduce it on a command line,
// one per flag occurrence: one per item for stringArray, one per pair for keyValue,
// and the single RenderValue string for every other type.
func RenderValues(type_ Type, value interface{}) ([]string, error)
```

No exported function changes its signature. The behaviour change is in what a `keyValue` flag accepts and in the pflag kind of the flag it registers (section 7).

## 7. Compatibility

### 7.1 One `keyValue` occurrence with several pairs

`--labels a:1,b:2` gave `{a: "1", b: "2"}`; it now gives `{a: "1,b:2"}`. Users repeat the flag. This is the intended change; the changelog and the PR say so.

### 7.2 Code that reads a `keyValue` flag from cobra directly

pflag refuses to read a flag as the wrong kind: `GetStringSlice` on a `StringArray` flag returns `trying to get stringSlice value of flag of type stringArray`. Code that bypasses glazed's gathering and reads a `keyValue` flag with `GetStringSlice` must switch to `GetStringArray`. In glazed that is the logging section: `InitLoggerFromCobra` reads `--log-area` with `GetStringSlice` (`pkg/cmds/logging/init.go`). It now reads the flag according to its kind. `ParseAreaOverrides`, which the logging code applies to the raw strings, splits at commas on its own; a log level never contains a comma, so `--log-area app.view=debug,app.db=warn` keeps working on that path.

The other logging path decodes the section's parsed values (`GetLoggingSettings`), where `--log-area app.view=debug,app.db=warn` now arrives as `{app.view: "debug,app.db=warn"}`. The logging code normalizes `LogAreas` through the same comma rule before use, so both paths accept the comma form for this one flag, where it is unambiguous.

> **Update after review (PR #648):** this normalization was wrong, and the comma form is gone. Splitting the decoded map after the fact lost the order of overrides: `--log-area app.view=debug,app.db=warn --log-area app.db=error` left `app.db` at `warn` or `error` depending on map iteration order. The maintainer chose simplicity over compatibility ("no need for backwards compatibility … simplicity and elegance, noone used those options anyway"), so `--log-area` now follows the `keyValue` rule like every other flag: one `area=level` per occurrence, the last one winning, on the section's field and on the root command's own flag (now a `StringArray`). A level containing a comma is an error that says to repeat the flag. `splitAreaLevels` and `repeatedStringFlag` are removed; `InitLoggerFromCobra` reads the flag with `GetStringArray`.

### 7.3 Environment variables

The env source keeps splitting `keyValue` values at commas (`APP_LABELS="a:1,b:2"`): a variable cannot repeat, and changing it would break existing configurations without helping the command line. The command line and the environment therefore differ for `keyValue`; the help pages say so.

### 7.4 Aliases

`create-alias` stores each flag as one string. A `StringArray` flag with one value is stored as that value; with several values, alias creation fails with a message naming the flag, because the alias format cannot hold several values without a separator. Before this change a `keyValue` flag was stored as pflag's `String()` form, `[a:1,b:2]`, which did not round-trip either.

## 8. Alternatives considered

- **A per-field option (`fields.WithSplitAtCommas(false)`).** It solves the same problem without a new type name, but it is invisible in YAML command files and in JSON schema, and every consumer that switches on `stringList` would need to consult it. A type is what YAML authors and jsverbs already use to choose parsing behaviour.
- **Change `stringList` to stop splitting.** It would fix free text everywhere at once, and break every command that documents `--fields a,b,c` or `--type 'mm.*,irq'`, including glazed's own output flags.
- **Keep everything and document CSV quoting.** `--set '"text=a, b"'` works, but nobody finds it, and a value containing a double quote still cannot be passed.
- **Split `keyValue` at commas only when every piece is a pair.** `--set 'msg=a, b=c'` would become two pairs; a heuristic that guesses wrong on ordinary prose is worse than a rule.

## 9. Implementation plan

1. `field-type.go`: the constant, `IsList`, `SplitsAtCommas`.
2. `cobra.go`:
   - `AddFieldsToCobraCommand`: a `TypeStringArray` case with `StringArray(P)`; `TypeKeyValue` registers `StringArray(P)`.
   - `GatherFlagsFromCobraCommand`: `TypeStringArray` read with `GetStringArray` and set like `stringList`; `TypeKeyValue` read with `GetStringArray`.
   - `GenerateUseString`: a `stringArray` argument gets the `...` suffix like `stringList`.
3. `parse.go`, `definitions.go` (empty value, default validity, reflect setters), `render.go` (`RenderValue`, the new `RenderValues`), `pkg/cmds/json-schema.go`, `pkg/lua/lua.go`, `pkg/codegen/glazed.go`: `TypeStringArray` beside `TypeStringList`.
4. `strings.go`: split only when `SplitsAtCommas()`.
5. `sources/update.go`: env values of `stringArray` as in section 5.
6. `pkg/cmds/logging/init.go`: read `--log-area` by its flag kind; normalize `LogAreas` on the decoded path.
7. `pkg/cli/cobra.go` (create-alias) and `pkg/cli/cliopatra/program.go` (rendering): `stringArray` and `keyValue` as in section 5.
8. Docs and examples: every help page and example that lists field types (section 11).

Pseudocode for the two cobra changes:

```go
case TypeStringArray:
    def := defaultStringList(field)          // the same conversion as stringList
    flagSet.StringArrayP(flagName, shortFlag, def, helpText)

case TypeKeyValue:
    def := defaultPairs(field)               // map → ["k:v", …], as before
    flagSet.StringArrayP(flagName, shortFlag, def, helpText)

// gathering
case TypeStringArray:
    v, _ := cmd.Flags().GetStringArray(flagName)
    p.Update(v, options...)
case TypeKeyValue:
    v, _ := cmd.Flags().GetStringArray(flagName)
    … as before: changed and empty → {}; otherwise ParseField(v) …
```

## 10. Tests

- cobra: `stringArray` keeps `a join, faster` and `say "hi"` whole; repeated occurrences append; the default applies when the flag is absent; `stringList` still splits `a,b`.
- cobra: `keyValue` with `--set 'text=a join, faster'` gives `{"text": "a join, faster"}`; repeated flags merge; `--set a:1,b:2` gives `{"a": "1,b:2"}`; a map default still applies.
- `GatherFlagsFromStringList`: the same cases.
- env: `stringArray` from a JSON array and from a plain value; `keyValue` still splits.
- a positional `stringArray` argument.
- logging: `--log-area app.view=debug,app.db=warn` through `InitLoggerFromCobra` and through the decoded settings.
- `RenderValues`; alias creation for both types.
- JSON schema for `stringArray`.

## 11. Documentation to update

- `pkg/doc/topics/19-writing-yaml-commands.md` (the type list; `keyValue`'s "comma-separated" wording),
- `pkg/doc/topics/commands-reference.md` (the field type reference),
- `pkg/doc/topics/16-adding-field-types.md` (the checklist of places a type touches),
- `pkg/doc/topics/09-gather-flags-from-string-list.md` (list splitting),
- `pkg/doc/topics/10-template-command.md` (the supported type list),
- `pkg/doc/topics/logging-section.md` (`--log-area` and commas),
- `cmd/examples/field-types/` (the example command and its README),
- `changelog.md` / release notes.

## 12. Follow-ups outside glazed

- go-go-goja `pkg/jsverbs/command.go`, `glazedFieldType`: map `"stringarray"` to `fields.TypeStringArray` (`"keyvalue"` is already mapped), after a glazed release.
- slop: bump glazed and go-go-goja.
- Tap (`apps/tap/verbs/index.js`): declare `--set`, `--field` and `--param` as `stringArray`, and quote the whole argument in its errors.
