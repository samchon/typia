package main

import (
  "encoding/json"
  "os"
  "path/filepath"
  "strings"
  "testing"

  "github.com/samchon/ttsc/packages/ttsc/driver"
)

// The driver pairs manifest entries with registrations by position, and Go
// runs package init functions in file-name order. Registering the read-only
// linked check probe first (position 0, before build_emit_hook_observations_test.go)
// lets check-stage tests select a single-entry manifest without activating a
// mutating ProgramPlugin. Transform-stage manifests place an inert
// stage="transform" entry at position 0, which this probe ignores because it
// implements only CheckDiagnostics.
func init() { driver.RegisterPlugin(typiaLinkedCheckProbe{}) }

type typiaLinkedCheckProbe struct{}

func (typiaLinkedCheckProbe) CheckDiagnostics(_ *driver.Program, ctx driver.PluginContext) []driver.Diagnostic {
  configPath := filepath.Join(ctx.Cwd, "lint.config.json")
  peer := filepath.Join(ctx.Cwd, "peer", "tsconfig.json")
  data, err := os.ReadFile(configPath)
  if err != nil {
    ctx.ReportWorkspaceChecks("", nil, map[string]string{configPath: "missing"})
    return []driver.Diagnostic{{Severity: driver.SeverityError, Message: "linked-check: config missing"}}
  }
  mode := strings.TrimSpace(string(data))
  switch mode {
  case "warn":
    ctx.ReportWorkspaceChecks(ctx.Tsconfig, []string{peer}, map[string]string{configPath: "file"})
    return []driver.Diagnostic{{Severity: driver.SeverityWarning, Message: "linked-check: advisory warning"}}
  case "error":
    ctx.ReportWorkspaceChecks("", nil, map[string]string{configPath: "file"})
    return []driver.Diagnostic{{Severity: driver.SeverityError, Message: "linked-check: blocking error"}}
  default:
    ctx.ReportWorkspaceChecks(ctx.Tsconfig, []string{peer}, map[string]string{configPath: "file"})
    return nil
  }
}

func typiaLinkedCheckManifest(t *testing.T) string {
  t.Helper()
  payload, err := json.Marshal([]driver.PluginEntry{
    {Name: "linked-check-probe", Stage: "check"},
  })
  if err != nil {
    t.Fatal(err)
  }
  return string(payload)
}
