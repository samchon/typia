package main

import (
  "encoding/json"
  "path/filepath"
  "slices"
  "strings"
  "testing"

  shimcompiler "github.com/microsoft/typescript-go/shim/compiler"
  shimtspath "github.com/microsoft/typescript-go/shim/tspath"
  "github.com/samchon/ttsc/packages/ttsc/driver"
)

// TestTypiaCheckServeLinkedDiagnostics verifies that `ttsc-typia check-serve`
// shares one resident Program with linked check plugins: warning-only findings
// keep exit 0 while errors return exit 2, external-only edits invalidate the
// linked check without reloading the Program, and workspace delegation metadata
// is forwarded in every response.
//
// Linking `@ttsc/lint` into `ttsc-typia` eliminates the duplicate Program load
// on every watch cycle. If warning-only findings failed with status 2, or
// external edits returned a stale cached answer, or workspace delegation fields
// were dropped, the single-Program watch path would disagree with standalone
// checks.
//
//  1. Configure typiaLinkedCheckProbe at manifest position 0 with
//     `TTSC_LINKED_CHECK_DIAGNOSTICS=1` and a warning config.
//  2. Assert initial `check-serve` returns status 0 with the warning in stderr,
//     forwarded workspace metadata, and `IncrementalDiagnostics == true`,
//     matching cold `check`.
//  3. Send an external-only edit switching the config to `"error"`, requiring
//     status 2, the error message, cleared delegation, and no Program reload.
//  4. Send an external-only edit switching the config to `"clean"`, requiring
//     status 0 on the same Program with zero re-analyzed typia files.
//  5. Break typia while the config is `"warn"`, requiring status 3 with BOTH
//     the linked warning and the typia transform diagnostic in stderr.
//
// @evidence contracts/testing.md#behavioral-verification Real check-serve requests run against a registered linkedDiagnosticPlugin through driver.Program.Diagnostics, exercising reportTypiaProgramDiagnostics, InvalidateLinkedDiagnostics, and LinkedWorkspaceChecks end-to-end.
// @evidence contracts/testing.md#independent-expectations Cold one-shot `check` is the oracle for status and stderr; the probe's authored warning/error/clean modes and workspace metadata define the expected delegation fields and reload counts independently of check-serve.
// @evidence contracts/testing.md#distinguishing-cases Warning-only exit 0, blocking error exit 2, external-only invalidation without reload, clean recovery reusing cached typia analysis, and combined linked warning + typia transform failure exit 3.
// @evidence contracts/testing.md#execution-ownership The native Go runner discovers this unit test; it selects typiaLinkedCheckProbe at position 0 and drives checkServeState in process with t.Setenv isolating environment state.
func TestTypiaCheckServeLinkedDiagnostics(t *testing.T) {
  root := checkServeProject(t)
  mainPath := filepath.Join(root, "src", "main.ts")
  typiaCheckWrite(t, mainPath, typiaCheckValidSource)
  configPath := filepath.Join(root, "lint.config.json")
  peer := filepath.Join(root, "peer", "tsconfig.json")
  typiaCheckWrite(t, configPath, "warn\n")
  typiaCheckWrite(t, peer, "{}\n")

  t.Setenv("TTSC_LINKED_CHECK_DIAGNOSTICS", "1")
  t.Setenv(driver.LinkedPluginsEnv, typiaLinkedCheckManifest(t))

  tsconfig := filepath.Join(root, "tsconfig.json")
  args := []string{"--tsconfig=" + tsconfig, "--cwd=" + root, "--workspace-projects"}
  flags, ok := parseBuildFlags("check-serve", args)
  if !ok {
    t.Fatal("parseBuildFlags rejected check-serve args with --workspace-projects")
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

  // 1. Warning-only linked check: prints warning, preserves exit 0, forwards workspace metadata.
  warned := send(checkServeRequest{})
  if warned.Status != 0 || !warned.TypeScriptDiagnosticsReported ||
    !warned.Telemetry.IncrementalDiagnostics ||
    warned.Telemetry.ProgramLoads != 1 || warned.Telemetry.ProgramUpdates != 0 ||
    !strings.Contains(warned.Stderr, "linked-check: advisory warning") ||
    warned.WorkspaceOwner != tsconfig ||
    !slices.Equal(warned.WorkspaceConfigs, []string{peer}) ||
    warned.WorkspaceInputs[configPath] != "file" {
    t.Fatalf("warning cycle = %#v", warned)
  }
  checkServeAssertCold(t, args, warned)

  // 2. External-only edit to "error": invalidates linked check without reloading Program.
  typiaCheckWrite(t, configPath, "error\n")
  errored := send(checkServeRequest{Changed: []string{configPath}, External: []string{configPath}})
  if errored.Status != 2 || !errored.TypeScriptDiagnosticsReported ||
    !errored.Telemetry.Reused || !errored.Telemetry.IncrementalDiagnostics ||
    errored.Telemetry.ProgramLoads != 1 || errored.Telemetry.ProgramUpdates != 0 ||
    !strings.Contains(errored.Stderr, "linked-check: blocking error") ||
    errored.WorkspaceOwner != "" || len(errored.WorkspaceConfigs) != 0 ||
    errored.WorkspaceInputs[configPath] != "file" {
    t.Fatalf("external error cycle = %#v", errored)
  }
  checkServeAssertCold(t, args, errored)

  // 3. External-only edit to "clean": same Program, zero typia files re-analyzed.
  //    On case-insensitive filesystems, differing filename case between Changed
  //    and External must still match without retiring the resident Program.
  typiaCheckWrite(t, configPath, "clean\n")
  changedConfigPath := configPath
  tsProg := state.session.Program().TSProgram
  upperConfigPath := filepath.Join(filepath.Dir(configPath), strings.ToUpper(filepath.Base(configPath)))
  if shimcompiler.ProgramPathKey(tsProg, shimtspath.ToRootedFilePath(upperConfigPath, tsProg.GetCurrentDirectory())) ==
    shimcompiler.ProgramPathKey(tsProg, shimtspath.ToRootedFilePath(configPath, tsProg.GetCurrentDirectory())) {
    changedConfigPath = upperConfigPath
  }
  cleaned := send(checkServeRequest{Changed: []string{changedConfigPath}, External: []string{configPath}})
  if cleaned.Status != 0 || cleaned.Stderr != "" ||
    !cleaned.Telemetry.Reused || !cleaned.Telemetry.IncrementalDiagnostics ||
    cleaned.Telemetry.ProgramLoads != 1 || cleaned.Telemetry.ProgramUpdates != 0 ||
    cleaned.WorkspaceOwner != tsconfig || !slices.Equal(cleaned.WorkspaceConfigs, []string{peer}) {
    t.Fatalf("external clean cycle = %#v", cleaned)
  }
  if state.analysis == nil || state.analysis.analyzedLastRun != 0 {
    t.Fatalf("external-only edit re-analyzed %d typia files, want 0", state.analysis.analyzedLastRun)
  }
  checkServeAssertCold(t, args, cleaned)

  // 4. Linked warning + typia transform error: warning does not mask typia analysis,
  //    both diagnostics appear and status is 3.
  typiaCheckWrite(t, configPath, "warn\n")
  typiaCheckWrite(t, mainPath, transformDiagnosticSource)
  both := send(checkServeRequest{Changed: []string{configPath, mainPath}, External: []string{configPath}})
  if both.Status != 3 || !both.Telemetry.Reused ||
    both.Telemetry.ProgramLoads != 1 || both.Telemetry.ProgramUpdates != 1 ||
    !strings.Contains(both.Stderr, "linked-check: advisory warning") ||
    !strings.Contains(filepath.ToSlash(both.Stderr), "src/main.ts:3:9 - error TS(typia.is):") {
    t.Fatalf("warning + typia error cycle = %#v", both)
  }
  checkServeAssertCold(t, args, both)
}
