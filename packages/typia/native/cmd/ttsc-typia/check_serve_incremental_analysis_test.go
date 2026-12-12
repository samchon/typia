package main

import (
  "encoding/json"
  "path/filepath"
  "strings"
  "testing"
)

// TestCheckServeIncrementalAnalysis verifies that `check-serve` enables
// incremental compiler diagnostics and narrows typia transform analysis to the
// affected reverse-reference closure while preserving soundness across no-op
// saves, JSDoc edits, skipped TypeScript-error cycles, global-scope edits,
// module augmentations, and UMD global declarations.
//
// Re-running typia's transformer on every emitted file after a single-file edit
// turns watch latency proportional to the whole workspace. The resident host
// must skip unaffected files without missing transitive importers, comment-only
// JSDoc tag edits, accumulated edits behind a failing TypeScript cycle, or
// program-wide declarations (global scope, module augmentations, UMD globals).
//
//  1. Load a multi-file project (model -> consumer, aug.ts -> model, unrelated,
//     globals.d.ts -> consumer_global, umd.d.ts -> consumer_umd) and require
//     incremental diagnostics and full initial analysis matching cold `check`.
//  2. Send a no-op save of `model.ts`, requiring zero Program updates and
//     cached answer reuse.
//  3. Edit only `unrelated.ts` to fail typia, requiring only 1 file to
//     re-analyze and matching cold `check`.
//  4. Edit `model.ts` with an invalid JSDoc `@type int` tag on a `string`
//     property (comment-only), requiring `model.ts`, `aug.ts`, and `consumer.ts`
//     to re-analyze while preserving `unrelated.ts`'s cached diagnostic.
//  5. Break TypeScript in `model.ts` so analysis is skipped, then fix the
//     TypeScript error while keeping the JSDoc change, verifying pending
//     changes survive skipped cycles.
//  6. Edit global-scope `globals.d.ts`, module-augmenting `aug.ts`, and UMD
//     global `umd.d.ts` and its imported type, requiring full cache invalidation and exact cold
//     `check` parity each time.
//
// @evidence contracts/testing.md#behavioral-verification checkServeState runs real incremental Session updates and analyzeTypiaProgramWithCache; assertions verify Telemetry.IncrementalDiagnostics, ProgramUpdates on no-op saves, per-cycle analyzedLastRun counts, and byte-for-byte stderr/status parity with cold `check`.
// @evidence contracts/testing.md#independent-expectations Cold one-shot `check` of the same on-disk files is the differential oracle for status and diagnostics; the reverse-reference closure sizes follow independently from the authored import graph, no-op save invariance, and program-wide declaration rules.
// @evidence contracts/testing.md#distinguishing-cases No-op save reuse, positive unaffected reuse (unrelated edit skips every other file), transitive JSDoc-only invalidation (model -> consumer while keeping unrelated's cached error), pending-change survival across a TS-error cycle, and program-wide full invalidation (globals.d.ts, module augmentation, and UMD `export as namespace`).
// @evidence contracts/testing.md#execution-ownership The native Go runner discovers this unit test; it drives checkServeState directly in process against temporary fixture files and compares against in-process cold `check`.
func TestCheckServeIncrementalAnalysis(t *testing.T) {
  root := t.TempDir()
  transformDiagnosticWriteTypiaStub(t, root)
  typiaCheckWrite(t, filepath.Join(root, "tsconfig.json"), `{
  "compilerOptions": {
    "target": "ES2022",
    "module": "commonjs",
    "moduleResolution": "bundler",
    "ignoreDeprecations": "6.0",
    "allowUmdGlobalAccess": true,
    "types": ["*"],
    "strict": true,
    "skipLibCheck": true,
    "removeComments": true,
    "noEmit": true
  },
  "include": ["src"]
}
`)
  modelPath := filepath.Join(root, "src", "model.ts")
  consumerPath := filepath.Join(root, "src", "consumer.ts")
  unrelatedPath := filepath.Join(root, "src", "unrelated.ts")
  globalDeclPath := filepath.Join(root, "src", "globals.d.ts")
  globalConsumerPath := filepath.Join(root, "src", "consumer_global.ts")
  augPath := filepath.Join(root, "src", "aug.ts")
  umdDeclPath := filepath.Join(root, "src", "umd.d.ts")
  payloadPath := filepath.Join(root, "src", "payload.d.ts")
  umdConsumerPath := filepath.Join(root, "src", "consumer_umd.ts")

  typiaCheckWrite(t, modelPath, "export interface Model {\n  label: string;\n}\n")
  typiaCheckWrite(t, consumerPath, `import typia from "typia";
import type { Model } from "./model";
export const isModel = (input: unknown): input is Model =>
  typia.is<Model>(input);
`)
  typiaCheckWrite(t, unrelatedPath, `import typia from "typia";
export const isLabel = (input: unknown): input is { label: string } =>
  typia.is<{ label: string }>(input);
`)
  typiaCheckWrite(t, globalDeclPath, "interface GlobalTag {\n  name: string;\n}\n")
  typiaCheckWrite(t, globalConsumerPath, `import typia from "typia";
export const isGlobal = (input: unknown): input is GlobalTag =>
  typia.is<GlobalTag>(input);
`)
  typiaCheckWrite(t, augPath, `export {};
declare module "./model" {
  interface Model {
    extra?: string;
  }
}
`)
  typiaCheckWrite(t, payloadPath, "export interface UmdValue { code: string; }\n")
  typiaCheckWrite(t, umdDeclPath, "import type { UmdValue as Base } from './payload';\nexport interface UmdValue extends Base { id: string; }\nexport as namespace UmdTag;\n")
  typiaCheckWrite(t, umdConsumerPath, `import typia from "typia";
export const isUmd = (input: unknown): input is UmdTag.UmdValue =>
  typia.is<UmdTag.UmdValue>(input);
`)

  args := []string{"--tsconfig=" + filepath.Join(root, "tsconfig.json"), "--cwd=" + root}
  flags, ok := parseBuildFlags("check-serve", args)
  if !ok {
    t.Fatal("parseBuildFlags rejected valid check-serve args")
  }
  flags.noEmit = true
  settings, code := prepareBuild("ttsc-typia check-serve", flags)
  if code != 0 {
    t.Fatalf("prepareBuild failed with %d", code)
  }
  state := &checkServeState{settings: settings, outDir: flags.outDir}
  defer state.close()

  send := func(req checkServeRequest) checkServeResponse {
    t.Helper()
    raw, err := json.Marshal(req)
    if err != nil {
      t.Fatal(err)
    }
    return state.handle(string(raw))
  }

  // 1. Initial load: all 6 emitted files analyzed, incremental diagnostics enabled.
  const totalEmitted = 6
  first := send(checkServeRequest{})
  if first.Status != 0 || !first.Telemetry.IncrementalDiagnostics ||
    first.Telemetry.ProgramLoads != 1 || first.Telemetry.ProgramUpdates != 0 || first.Telemetry.Reused {
    t.Fatalf("first cycle = %#v", first)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("initial analyzed count = %v, want %d", state.analysis, totalEmitted)
  }
  checkServeAssertCold(t, args, first)

  // 2. No-op save of model.ts -> zero Program updates, cached answer reused.
  noop := send(checkServeRequest{Changed: []string{modelPath}})
  if noop.Status != 0 || !noop.Telemetry.Reused || !noop.Telemetry.IncrementalDiagnostics ||
    noop.Telemetry.ProgramLoads != 1 || noop.Telemetry.ProgramUpdates != 0 {
    t.Fatalf("no-op save cycle = %#v", noop)
  }
  checkServeAssertCold(t, args, noop)

  // 3. Edit only unrelated.ts -> only 1 file re-analyzes.
  typiaCheckWrite(t, unrelatedPath, transformDiagnosticSource)
  second := send(checkServeRequest{Changed: []string{unrelatedPath}})
  if second.Status != 3 || !second.Telemetry.Reused || !second.Telemetry.IncrementalDiagnostics ||
    second.Telemetry.ProgramLoads != 1 || second.Telemetry.ProgramUpdates != 1 {
    t.Fatalf("unrelated edit cycle = %#v", second)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != 1 {
    t.Fatalf("unrelated edit analyzed %d files, want 1", state.analysis.analyzedLastRun)
  }
  if !strings.Contains(filepath.ToSlash(second.Stderr), "src/unrelated.ts:3:9 - error TS(typia.is):") {
    t.Fatalf("unrelated edit lost diagnostic:\n%s", second.Stderr)
  }
  checkServeAssertCold(t, args, second)

  // 4. Comment-only JSDoc tag edit in model.ts -> re-analyzes model.ts, aug.ts,
  //    and consumer.ts (3 files) and preserves unrelated.ts's cached error.
  typiaCheckWrite(t, modelPath, "export interface Model {\n  /** @type int */\n  label: string;\n}\n")
  third := send(checkServeRequest{Changed: []string{modelPath}})
  if third.Status != 3 || !third.Telemetry.Reused || !third.Telemetry.IncrementalDiagnostics ||
    third.Telemetry.ProgramLoads != 1 || third.Telemetry.ProgramUpdates != 2 {
    t.Fatalf("model JSDoc edit cycle = %#v", third)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != 3 {
    t.Fatalf("model edit analyzed %d files, want 3 (model + aug + consumer)", state.analysis.analyzedLastRun)
  }
  if !strings.Contains(filepath.ToSlash(third.Stderr), "src/consumer.ts") ||
    !strings.Contains(filepath.ToSlash(third.Stderr), "src/unrelated.ts") {
    t.Fatalf("model edit must report both consumer and cached unrelated diagnostics:\n%s", third.Stderr)
  }
  checkServeAssertCold(t, args, third)

  // 5. Fix unrelated.ts, then break TypeScript in model.ts (skipping analysis),
  //    then fix TypeScript while removing the invalid JSDoc tag: pendingChanged
  //    must carry through the skipped cycle and re-analyze consumer.ts cleanly.
  typiaCheckWrite(t, unrelatedPath, `import typia from "typia";
export const isLabel = (input: unknown): input is { label: string } =>
  typia.is<{ label: string }>(input);
`)
  cleanUnrelated := send(checkServeRequest{Changed: []string{unrelatedPath}})
  if cleanUnrelated.Status != 3 || state.analysis.analyzedLastRun != 1 {
    t.Fatalf("fix unrelated cycle = %#v (analyzed=%d)", cleanUnrelated, state.analysis.analyzedLastRun)
  }
  checkServeAssertCold(t, args, cleanUnrelated)

  typiaCheckWrite(t, modelPath, "export interface Model {\n  label: string;\n}\nexport const broken: number = \"bad\";\n")
  tsError := send(checkServeRequest{Changed: []string{modelPath}})
  if tsError.Status != 2 || !tsError.Telemetry.Reused {
    t.Fatalf("TS error cycle = %#v", tsError)
  }
  checkServeAssertCold(t, args, tsError)

  typiaCheckWrite(t, modelPath, "export interface Model {\n  label: string;\n}\n")
  recovered := send(checkServeRequest{Changed: []string{modelPath}})
  if recovered.Status != 0 || !recovered.Telemetry.Reused || state.analysis.analyzedLastRun != 3 {
    t.Fatalf("recovered cycle = %#v (analyzed=%d)", recovered, state.analysis.analyzedLastRun)
  }
  checkServeAssertCold(t, args, recovered)

  // 6a. Edit global-scope globals.d.ts -> FileAffectsGlobalScope invalidates the
  //     entire cache so all emitted files re-analyze and catch consumer_global.ts.
  typiaCheckWrite(t, globalDeclPath, "interface GlobalTag {\n  /** @type int */\n  name: string;\n}\n")
  globalEdit := send(checkServeRequest{Changed: []string{globalDeclPath}})
  if globalEdit.Status != 3 || !globalEdit.Telemetry.Reused || !globalEdit.Telemetry.IncrementalDiagnostics {
    t.Fatalf("global edit cycle = %#v", globalEdit)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("global edit analyzed %d files, want %d", state.analysis.analyzedLastRun, totalEmitted)
  }
  if !strings.Contains(filepath.ToSlash(globalEdit.Stderr), "src/consumer_global.ts") {
    t.Fatalf("global edit missed consumer_global.ts diagnostic:\n%s", globalEdit.Stderr)
  }
  checkServeAssertCold(t, args, globalEdit)

  // Restore globals.d.ts cleanly before testing module augmentation and UMD global.
  typiaCheckWrite(t, globalDeclPath, "interface GlobalTag {\n  name: string;\n}\n")
  globalClean := send(checkServeRequest{Changed: []string{globalDeclPath}})
  if globalClean.Status != 0 || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("global restore cycle = %#v", globalClean)
  }
  checkServeAssertCold(t, args, globalClean)

  // 6b. Edit module-augmenting aug.ts -> ModuleAugmentations invalidates the
  //     entire cache so consumer.ts catches the invalid tag on the augmented property.
  typiaCheckWrite(t, augPath, `export {};
declare module "./model" {
  interface Model {
    /** @type int */
    extra?: string;
  }
}
`)
  augEdit := send(checkServeRequest{Changed: []string{augPath}})
  if augEdit.Status != 3 || !augEdit.Telemetry.Reused || !augEdit.Telemetry.IncrementalDiagnostics {
    t.Fatalf("augmentation edit cycle = %#v", augEdit)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("augmentation edit analyzed %d files, want %d", state.analysis.analyzedLastRun, totalEmitted)
  }
  if !strings.Contains(filepath.ToSlash(augEdit.Stderr), "src/consumer.ts") {
    t.Fatalf("augmentation edit missed consumer.ts diagnostic:\n%s", augEdit.Stderr)
  }
  checkServeAssertCold(t, args, augEdit)

  typiaCheckWrite(t, augPath, `export {};
declare module "./model" {
  interface Model {
    extra?: string;
  }
}
`)
  augClean := send(checkServeRequest{Changed: []string{augPath}})
  if augClean.Status != 0 || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("augmentation restore cycle = %#v", augClean)
  }
  checkServeAssertCold(t, args, augClean)

  typiaCheckWrite(t, payloadPath, "export interface UmdValue {\n  /** @type int */\n  code: string;\n}\n")
  indirect := send(checkServeRequest{Changed: []string{payloadPath}})
  if indirect.Status != 3 || !strings.Contains(filepath.ToSlash(indirect.Stderr), "src/consumer_umd.ts") {
    t.Fatalf("indirect UMD edit missed consumer_umd.ts diagnostic: %s", indirect.Stderr)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("indirect UMD edit did not invalidate every file")
  }
  checkServeAssertCold(t, args, indirect)
  typiaCheckWrite(t, payloadPath, "export interface UmdValue { code: string; }\n")
  restored := send(checkServeRequest{Changed: []string{payloadPath}})
  if restored.Status != 0 || state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("indirect UMD restore cycle = %#v", restored)
  }
  checkServeAssertCold(t, args, restored)

  // 6c. Edit UMD global umd.d.ts -> KindNamespaceExportDeclaration invalidates
  //     the entire cache so consumer_umd.ts catches the invalid tag.
  typiaCheckWrite(t, umdDeclPath, "import type { UmdValue as Base } from './payload';\nexport interface UmdValue extends Base {\n  /** @type int */\n  id: string;\n}\nexport as namespace UmdTag;\n")
  umdEdit := send(checkServeRequest{Changed: []string{umdDeclPath}})
  if umdEdit.Status != 3 || !umdEdit.Telemetry.Reused || !umdEdit.Telemetry.IncrementalDiagnostics {
    t.Fatalf("UMD global edit cycle = %#v", umdEdit)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != totalEmitted {
    t.Fatalf("UMD global edit analyzed %d files, want %d", state.analysis.analyzedLastRun, totalEmitted)
  }
  if !strings.Contains(filepath.ToSlash(umdEdit.Stderr), "src/consumer_umd.ts") {
    t.Fatalf("UMD global edit missed consumer_umd.ts diagnostic:\n%s", umdEdit.Stderr)
  }
  checkServeAssertCold(t, args, umdEdit)
}
