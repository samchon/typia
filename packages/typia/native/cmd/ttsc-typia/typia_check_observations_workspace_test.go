package main

import (
  "encoding/json"
  "io"
  "os"
  "path/filepath"
  "slices"
  "strings"
  "testing"

  "github.com/samchon/ttsc/packages/ttsc/driver"
)

// TestTypiaCheckObservationsWorkspace verifies that one-shot `ttsc-typia check`
// accepts `--check-observations-json` and `--workspace-projects`, publishes
// linked workspace delegation metadata while keeping warning-only checks at
// exit 0, and rejects invalid private observation path usage.
//
// When ttsc runs a one-shot shared check through `ttsc-typia`, it reads
// workspace delegation from the check-observations file and requires resident
// `check-serve` to reject one-shot private result paths.
//
//  1. Run one-shot `check --check-observations-json=<abs> --workspace-projects`
//     with the linked check probe emitting a warning and workspace metadata.
//  2. Assert exit 0, warning in stderr, and workspaceOwner/Configs/Inputs in
//     the written observations JSON.
//  3. Assert a relative `--check-observations-json` path fails with exit 2 and
//     `check-serve --check-observations-json=<abs>` fails with exit 2.
//
// @evidence contracts/testing.md#behavioral-verification Exercises run("check") and runCheckServe with real flags, linked check diagnostics and file publication, asserting exit codes, stderr and decoded JSON fields.
// @evidence contracts/testing.md#independent-expectations Authored fixture warning config and peer tsconfig fix the expected exit status and JSON workspace delegation fields; the command protocol requires absolute one-shot paths and forbids them in check-serve.
// @evidence contracts/testing.md#distinguishing-cases Valid absolute observation path with warning-only linked check (exit 0), relative observation path rejection (exit 2), and check-serve private-path rejection (exit 2).
// @evidence contracts/testing.md#execution-ownership The native Go runner discovers this unit test; it invokes run and runCheckServe in process against temporary directories and selects typiaLinkedCheckProbe at manifest position 0.
func TestTypiaCheckObservationsWorkspace(t *testing.T) {
  root := checkServeProject(t)
  typiaCheckWrite(t, filepath.Join(root, "src", "main.ts"), typiaCheckValidSource)
  configPath := filepath.Join(root, "lint.config.json")
  peer := filepath.Join(root, "peer", "tsconfig.json")
  typiaCheckWrite(t, configPath, "warn\n")
  typiaCheckWrite(t, peer, "{}\n")

  t.Setenv("TTSC_LINKED_CHECK_DIAGNOSTICS", "1")
  t.Setenv(driver.LinkedPluginsEnv, typiaLinkedCheckManifest(t))

  tsconfig := filepath.Join(root, "tsconfig.json")
  obsPath := filepath.Join(root, "check-observations.json")
  _, errText, code := ttscTypiaTestCapture(func() int {
    return run([]string{
      "check",
      "--tsconfig=" + tsconfig,
      "--cwd=" + root,
      "--workspace-projects",
      "--check-observations-json=" + obsPath,
    })
  })
  if code != 0 || !strings.Contains(errText, "linked-check: advisory warning") {
    t.Fatalf("check with observations = %d, stderr=%q", code, errText)
  }
  data, err := os.ReadFile(obsPath)
  if err != nil {
    t.Fatalf("read check observations: %v", err)
  }
  var parsed struct {
    WorkspaceOwner   string            `json:"workspaceOwner"`
    WorkspaceConfigs []string          `json:"workspaceConfigs"`
    WorkspaceInputs  map[string]string `json:"workspaceInputs"`
  }
  if err := json.Unmarshal(data, &parsed); err != nil {
    t.Fatalf("unmarshal check observations: %v", err)
  }
  if parsed.WorkspaceOwner != tsconfig ||
    !slices.Equal(parsed.WorkspaceConfigs, []string{peer}) ||
    parsed.WorkspaceInputs[configPath] != "file" {
    t.Fatalf("observations workspace fields = %#v", parsed)
  }

  _, relErr, relCode := ttscTypiaTestCapture(func() int {
    return run([]string{
      "check",
      "--tsconfig=" + tsconfig,
      "--cwd=" + root,
      "--check-observations-json=relative.json",
    })
  })
  if relCode != 2 || !strings.Contains(relErr, "must be absolute") {
    t.Fatalf("relative check-observations path = %d, stderr=%q", relCode, relErr)
  }

  _, serveErr, serveCode := ttscTypiaTestCapture(func() int {
    return runCheckServe(strings.NewReader(""), io.Discard, []string{
      "--tsconfig=" + tsconfig,
      "--cwd=" + root,
      "--check-observations-json=" + obsPath,
    })
  })
  if serveCode != 2 || !strings.Contains(serveErr, "private result paths") {
    t.Fatalf("check-serve with check-observations = %d, stderr=%q", serveCode, serveErr)
  }
}
