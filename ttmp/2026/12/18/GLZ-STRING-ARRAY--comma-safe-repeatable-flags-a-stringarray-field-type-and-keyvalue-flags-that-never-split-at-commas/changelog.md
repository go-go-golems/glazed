# Changelog

## 2026-12-18

- Initial workspace created

## 2026-12-18

Investigation and design: pflag StringSlice splits every occurrence as CSV (commas split, inner quotes rejected); decision: a stringArray type and keyValue registered as StringArray, stringList unchanged.

## 2026-12-18

Implementation ab6d67f (stringArray; keyValue as StringArray; SplitsAtCommas; env, logging, alias, cliopatra) with 18 new tests; docs, example, changelog, prompto template and skill updated.

## 2026-12-18

PR #648 opened: https://github.com/go-go-golems/glazed/pull/648

## 2026-12-18

Vault report: Projects/2026/12/18/PROJECT REPORT - GLZ-STRING-ARRAY - … (vault 8f19e99), crosslinked.

## 2026-12-18

Review of PR #648: an empty keyValue occurrence adds no pair; --log-area is one area=level per occurrence (comma form removed: splitting after the decoded map lost the order of overrides); CI lint sets up the module's Go.
