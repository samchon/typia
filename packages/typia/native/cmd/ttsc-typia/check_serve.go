//go:build !js

package main

import (
  "bufio"
  "bytes"
  "encoding/json"
  "fmt"
  "io"
  "os"
  "path/filepath"
  "strings"

  shimast "github.com/microsoft/typescript-go/shim/ast"
  shimcompiler "github.com/microsoft/typescript-go/shim/compiler"
  shimtspath "github.com/microsoft/typescript-go/shim/tspath"
  "github.com/samchon/ttsc/packages/ttsc/driver"
  "github.com/samchon/ttsc/packages/ttsc/driver/globalinputs"
  "github.com/samchon/ttsc/packages/ttsc/driver/residentmemory"
)

// checkServeRequest is one analysis watch cycle: the filesystem transitions
// since the previous cycle. Project, plugin and compiler options are fixed by
// the command line the host was started with.
type checkServeRequest struct {
  // Invalidate drops the resident Program before answering.
  Invalidate bool `json:"invalidate,omitempty"`

  // Changed lists the local files changed since the previous cycle.
  Changed []string `json:"changed,omitempty"`

  // External is the subset of Changed declared by a project-input snapshot.
  External []string `json:"external,omitempty"`
}

// checkServeTelemetry reports how the resident Program served the cycle.
type checkServeTelemetry struct {
  // PID identifies the resident host process.
  PID int `json:"pid"`

  // ProgramLoads counts initial loads and full Program reconstructions.
  ProgramLoads int `json:"programLoads"`

  // ProgramUpdates counts incremental updates that reused the Program graph.
  ProgramUpdates int `json:"programUpdates"`

  // Reused reports whether this cycle was answered without a new load.
  Reused bool `json:"reused"`

  // IncrementalDiagnostics reports that the resident Program carries per-file
  // semantic diagnostics to its next generation.
  IncrementalDiagnostics bool `json:"incrementalDiagnostics,omitempty"`
}

// checkServeResponse is one cycle's answer in the shape ttsc's resident check
// protocol reads: what one-shot `check` would print and return for the same
// files, plus the residency report.
type checkServeResponse struct {
  // Status is one-shot check's exit status for the same files.
  Status int `json:"status"`

  // Stdout is what one-shot check would print to stdout.
  Stdout string `json:"stdout"`

  // Stderr is what one-shot check would print to stderr.
  Stderr string `json:"stderr"`

  // Telemetry reports the resident Program's loads and updates.
  Telemetry checkServeTelemetry `json:"telemetry"`

  // ProgramFiles names the checked Program's files, default libraries under
  // their `bundled:///libs/` names, so the launcher needs no listing.
  ProgramFiles []string `json:"programFiles,omitempty"`

  // TypeScriptDiagnosticsReported acknowledges that Stderr holds the loaded
  // Program's complete diagnostic batch. Absent when loading failed.
  TypeScriptDiagnosticsReported bool `json:"typeScriptDiagnosticsReported,omitempty"`

  // Linked check adapters report the same workspace observations as a
  // standalone check. The launcher uses them for delegation and watching.
  WorkspaceOwner   string            `json:"workspaceOwner,omitempty"`
  WorkspaceConfigs []string          `json:"workspaceConfigs,omitempty"`
  WorkspaceInputs  map[string]string `json:"workspaceInputs,omitempty"`
}

// checkServeState owns at most one resident Program and the answer it gave.
//
// A Program stays resident only while no linked ProgramPlugin is selected:
// such a hook rewrites the parsed ASTs in place before typia reads them, so a
// reused Program would show the next cycle source an earlier cycle already
// rewrote. typia's own transformer leaves the ASTs untouched (see
// analyzeTypiaProgram), which is what lets every other Program stay.
type checkServeState struct {
  settings buildSettings
  outDir   string
  session  *driver.Session
  // retired is the session apply dropped. The next load takes its unchanged
  // parsed files and incremental diagnostics, then closes it.
  retired *driver.Session

  // analysis caches per-file typia transform diagnostics and the reverse
  // reference graph across incremental updates of the resident Program.
  analysis *typiaAnalysisCache

  // answer is the response for the resident generation. A cycle that applies
  // no change returns it, so the checker that served typia's type queries
  // never answers a second diagnostic request.
  answer *checkServeResponse

  loads   int
  updates int
}

// runCheckServe is typia's resident analysis check for `ttsc --noEmit --watch`.
// ttsc starts it in place of `check`, with check's arguments, once the
// descriptor declares `capabilities.residentCheck`. It reads one JSON request
// per line from in and writes one JSON response per request to out until in
// reaches EOF.
//
// Each response holds what one-shot `check` prints and returns for the same
// files. A known changed source is applied to the resident Program through
// driver.Session; an unknown path, an unreadable change or an invalidation
// loads it again, lending unchanged parsed files from the retired session.
// Exit status 2 reports a startup, read or response-write failure; check
// failures travel in each response.
//
// Membership comes from Session.Contains, which runs no linked hook, and
// updates go through the upstream UpdateProgram. The state holds at most one
// Program, its overlay of applied edits, its per-file analysis cache and one
// answer; invalidation, reload and stream end close the Program. Request and
// response buffers are per line, without a byte cap.
func runCheckServe(in io.Reader, out io.Writer, args []string) int {
  flags, ok := parseBuildFlags("check-serve", args)
  if !ok {
    return 2
  }
  if flags.observationsPath != "" || flags.checkObservationsPath != "" || flags.provenancePath != "" {
    fmt.Fprintln(stderr, "ttsc-typia check-serve: private result paths belong to a one-shot build")
    return 2
  }
  flags.noEmit = true
  settings, code := prepareBuild("ttsc-typia check-serve", flags)
  if code != 0 {
    return code
  }
  // driver.Session anchors its incremental updates on an absolute project root.
  if !filepath.IsAbs(settings.cwd) {
    absolute, err := filepath.Abs(settings.cwd)
    if err != nil {
      fmt.Fprintf(stderr, "ttsc-typia check-serve: cwd: %v\n", err)
      return 2
    }
    settings.cwd = absolute
  }
  state := &checkServeState{settings: settings, outDir: flags.outDir}
  defer state.close()
  memory := residentmemory.New(nil, residentmemory.IdlePeriod)
  defer memory.BeforeRequest()
  encoder := json.NewEncoder(out)
  reader := bufio.NewReader(in)
  for {
    raw, readErr := reader.ReadString('\n')
    if line := strings.TrimSpace(raw); line != "" {
      memory.BeforeRequest()
      if err := encoder.Encode(state.handle(line)); err != nil {
        fmt.Fprintf(stderr, "ttsc-typia check-serve: write error: %v\n", err)
        return 2
      }
      memory.AfterAnswer()
    }
    if readErr != nil {
      if readErr != io.EOF {
        fmt.Fprintf(stderr, "ttsc-typia check-serve: read error: %v\n", readErr)
        return 2
      }
      return 0
    }
  }
}

func (s *checkServeState) close() {
  if s.session != nil {
    _ = s.session.Close()
    s.session = nil
  }
  s.closeRetired()
  s.answer = nil
  s.analysis = nil
}

// retire drops the resident Program for a fresh load that may still take its
// unchanged files and incremental diagnostics.
func (s *checkServeState) retire() {
  if s.session != nil {
    s.closeRetired()
    s.retired = s.session
    s.session = nil
  }
  s.answer = nil
  s.analysis = nil
}

func (s *checkServeState) closeRetired() {
  if s.retired != nil {
    _ = s.retired.Close()
    s.retired = nil
  }
}

func (s *checkServeState) sourceFile(absPath string) *shimast.SourceFile {
  if s.session == nil || absPath == "" {
    return nil
  }
  prog := s.session.Program()
  if prog == nil || prog.TSProgram == nil {
    return nil
  }
  return prog.TSProgram.GetSourceFile(shimtspath.ToRootedFilePath(absPath, prog.TSProgram.GetCurrentDirectory()))
}

// handle answers one request line; a panic drops the resident Program.
func (s *checkServeState) handle(line string) (response checkServeResponse) {
  response = checkServeResponse{Status: 2}
  defer func() {
    if recovered := recover(); recovered != nil {
      s.close()
      response = checkServeResponse{
        Status: 2,
        Stderr: fmt.Sprintf("ttsc-typia check-serve: request panicked: %v\n", recovered),
      }
    }
    response.Telemetry.PID = os.Getpid()
    response.Telemetry.ProgramLoads = s.loads
    response.Telemetry.ProgramUpdates = s.updates
  }()
  var req checkServeRequest
  if err := json.Unmarshal([]byte(line), &req); err != nil {
    response.Stderr = fmt.Sprintf("ttsc-typia check-serve: invalid request: %v\n", err)
    return response
  }
  reused := s.apply(req)
  return s.check(reused)
}

// apply moves the resident Program to the request's filesystem state, or drops
// it when only a fresh load can: an invalidation, a path that is not a Program
// member and not a declared external input, or a change that cannot be read.
func (s *checkServeState) apply(req checkServeRequest) bool {
  if req.Invalidate {
    s.retire()
    return false
  }
  if s.session == nil {
    return false
  }
  if len(req.External) != 0 {
    s.answer = nil
    s.session.Program().InvalidateLinkedDiagnostics()
  }
  tsProg := s.session.Program().TSProgram
  externalKey := func(absPath string) shimtspath.PathKey {
    return shimcompiler.ProgramPathKey(tsProg, shimtspath.ToRootedFilePath(absPath, tsProg.GetCurrentDirectory()))
  }
  external := map[shimtspath.PathKey]struct{}{}
  for _, location := range req.External {
    if strings.TrimSpace(location) == "" {
      continue
    }
    if resolved, err := filepath.Abs(location); err == nil {
      external[externalKey(filepath.Clean(resolved))] = struct{}{}
    }
  }
  reused := true
  for _, location := range req.Changed {
    if strings.TrimSpace(location) == "" {
      s.retire()
      return false
    }
    resolved, err := filepath.Abs(location)
    if err != nil {
      s.retire()
      return false
    }
    resolved = filepath.Clean(resolved)
    if !s.session.Contains(resolved) {
      if _, declared := external[externalKey(resolved)]; declared {
        continue
      }
      s.retire()
      return false
    }
    content, err := os.ReadFile(resolved)
    if err != nil {
      s.retire()
      return false
    }
    oldProg := s.session.Program().TSProgram
    oldFile := s.sourceFile(resolved)
    if s.session.Apply(resolved, string(content)) {
      if s.session.Program().TSProgram != oldProg {
        s.answer = nil
        s.updates++
        newFile := s.sourceFile(resolved)
        if oldFile != newFile {
          if oldFile == nil || newFile == nil || globalinputs.AffectsProgramWideTypes(oldFile) || globalinputs.AffectsProgramWideTypes(newFile) {
            s.analysis = nil
          } else if s.analysis != nil {
            s.analysis.markChanged(shimcompiler.ProgramPathKey(s.session.Program().TSProgram, newFile.FileName()))
          }
        }
      }
    } else {
      // UpdateProgram reconstructed the Program: a real load, not a reuse.
      s.answer = nil
      s.loads++
      reused = false
      s.analysis = nil
    }
  }
  return reused
}

// check answers the current generation as one-shot check does, loading it
// first when no resident Program survived apply, and decides whether the
// Program stays for the next request.
func (s *checkServeState) check(reused bool) checkServeResponse {
  if s.session != nil && s.answer != nil {
    // Nothing the resident generation was built from changed, so a cold check
    // of the same files gives the same answer.
    response := *s.answer
    response.Telemetry.Reused = true
    return response
  }
  var out, errOut bytes.Buffer
  var prog *driver.Program
  var overlay *driver.OverlayFS
  if s.session != nil {
    prog = s.session.Program()
  } else {
    overlay = driver.NewOverlayFS(driver.DefaultFS())
    loadOptions := driver.LoadProgramOptions{
      ForceNoEmit:            true,
      OutDir:                 s.outDir,
      FS:                     overlay,
      IncrementalDiagnostics: true,
    }
    if s.retired != nil {
      loadOptions.LendFrom = s.retired.Program()
    }
    loaded, status := loadTypiaProgram(s.settings, loadOptions, &errOut)
    s.closeRetired()
    if status != 0 {
      if loaded != nil {
        _ = loaded.Close()
      }
      return checkServeResponse{Status: status, Stdout: out.String(), Stderr: errOut.String()}
    }
    s.loads++
    reused = false
    prog = loaded
    // A Program that does not become resident below, or a panic before that,
    // still releases its checker lease.
    defer func() {
      if s.session == nil {
        _ = loaded.Close()
      }
    }()
  }
  status := reportTypiaProgramDiagnostics(prog, s.settings.cwd, &errOut)
  if status == 0 {
    if s.analysis == nil && !prog.HasLinkedProgramPlugins() {
      s.analysis = newTypiaAnalysisCache()
    }
    status = analyzeTypiaProgramWithCache(prog, s.settings, s.analysis, &out, &errOut)
  }
  response := checkServeResponse{
    Status:                        status,
    Stdout:                        out.String(),
    Stderr:                        errOut.String(),
    ProgramFiles:                  programFileNames(prog),
    TypeScriptDiagnosticsReported: true,
  }
  response.WorkspaceOwner, response.WorkspaceConfigs, response.WorkspaceInputs = prog.LinkedWorkspaceChecks()
  response.Telemetry.Reused = reused
  // ApplyLinkedPlugins is latched per Program: after an analysis it returns
  // that outcome, and after failing Program diagnostics it only settles the
  // registry check, since no ProgramPlugin is linked when it is asked. A
  // latched failure would enter every later Diagnostics of this Program, which
  // a cold check never sees, so such a Program is not kept either.
  if prog.HasLinkedProgramPlugins() || prog.ApplyLinkedPlugins() != nil {
    s.close()
  } else {
    if s.session == nil {
      s.session = driver.NewSessionFromProgram(s.settings.cwd, overlay, prog)
    }
    response.Telemetry.IncrementalDiagnostics = prog.IncrementalDiagnostics()
    answer := response
    s.answer = &answer
  }
  return response
}

// programFileNames lists a Program's files as the compiler names them.
func programFileNames(prog *driver.Program) []string {
  if prog == nil || prog.TSProgram == nil {
    return nil
  }
  files := prog.TSProgram.SourceFiles()
  names := make([]string, 0, len(files))
  for _, file := range files {
    if file != nil {
      names = append(names, string(file.FileName()))
    }
  }
  return names
}
