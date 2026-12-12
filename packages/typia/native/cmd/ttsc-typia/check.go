package main

import (
  "fmt"
  "io"
  "strings"
  "sync"

  shimast "github.com/microsoft/typescript-go/shim/ast"
  shimcompiler "github.com/microsoft/typescript-go/shim/compiler"
  shimcore "github.com/microsoft/typescript-go/shim/core"
  shimprinter "github.com/microsoft/typescript-go/shim/printer"
  shimtspath "github.com/microsoft/typescript-go/shim/tspath"
  "github.com/samchon/ttsc/packages/ttsc/driver"
  nativecontext "github.com/samchon/typia/packages/typia/native/core/context"
  schemametadata "github.com/samchon/typia/packages/typia/native/core/schemas/metadata"
  nativetransform "github.com/samchon/typia/packages/typia/native/transform"
)

// typiaAnalysisCache retains per-file typia transform diagnostics across
// incremental Program updates in `check-serve`, together with the reverse
// compiler reference graph used to narrow re-analysis to affected files.
//
// Soundness relies on four guards:
//  1. A full reload, a reconstructed Program (`Session.Apply == false`), a
//     linked ProgramPlugin, or any edit to a file where
//     `fileAffectsProgramWideTypes` is true (global scope, module
//     augmentations, ambient string-literal module declarations, or UMD global
//     `export as namespace` declarations — before or after the edit) discards
//     the cache completely.
//  2. Pending changed paths accumulate across cycles whose TypeScript
//     diagnostics failed before analysis ran, so a later clean cycle still
//     re-analyzes every file affected by earlier edits.
//  3. Any file whose analysis wrote into `extras.Shared` (such as
//     `typia.llm.evaluation`'s whole-program `@probability` placement scan) is
//     re-analyzed whenever any file changes.
//  4. Reverse edges come from `shimcompiler.GetReferencedFilePaths` over every
//     non-bundled Program source file, built once per Program lineage when an
//     incremental edit first needs it (invariant while `UpdateProgram` reuses
//     the Program graph).
type typiaAnalysisCache struct {
  initialized       bool
  entries           map[shimtspath.PathKey]typiaCachedFileAnalysis
  pendingChanged    map[shimtspath.PathKey]struct{}
  wholeProgramFiles map[shimtspath.PathKey]struct{}
  reverseRefs       map[shimtspath.PathKey][]shimtspath.PathKey
  refsBuilt         bool
  analyzedLastRun   int
}

// fileAffectsProgramWideTypes reports whether editing file can alter types
// observed by files that do not transitively reference it.
func fileAffectsProgramWideTypes(file *shimast.SourceFile) bool {
  if file == nil {
    return false
  }
  if shimcompiler.FileAffectsGlobalScope(file) || len(file.ModuleAugmentations) > 0 {
    return true
  }
  if file.Statements != nil {
    for _, stmt := range file.Statements.Nodes {
      if stmt == nil {
        continue
      }
      if stmt.Kind == shimast.KindNamespaceExportDeclaration {
        return true
      }
      if stmt.Kind == shimast.KindModuleDeclaration {
        if name := stmt.Name(); name != nil && name.Kind == shimast.KindStringLiteral {
          return true
        }
      }
    }
  }
  return false
}

type typiaCachedFileAnalysis struct {
  file        *shimast.SourceFile
  diagnostics []typiaTransformDiagnostic
}

func newTypiaAnalysisCache() *typiaAnalysisCache {
  return &typiaAnalysisCache{
    entries:           map[shimtspath.PathKey]typiaCachedFileAnalysis{},
    pendingChanged:    map[shimtspath.PathKey]struct{}{},
    wholeProgramFiles: map[shimtspath.PathKey]struct{}{},
  }
}

func (c *typiaAnalysisCache) markChanged(path shimtspath.PathKey) {
  if c == nil || path == "" {
    return
  }
  if c.pendingChanged == nil {
    c.pendingChanged = map[shimtspath.PathKey]struct{}{}
  }
  c.pendingChanged[path] = struct{}{}
}

func (c *typiaAnalysisCache) ensureReverseRefs(program *shimcompiler.Program) {
  if c.refsBuilt || program == nil {
    return
  }
  c.reverseRefs = map[shimtspath.PathKey][]shimtspath.PathKey{}
  for _, file := range program.SourceFiles() {
    if file == nil || strings.HasPrefix(string(file.FileName()), "bundled:///") {
      continue
    }
    importer := shimcompiler.ProgramPathKey(program, file.FileName())
    seen := map[shimtspath.PathKey]struct{}{}
    for _, raw := range shimcompiler.GetReferencedFilePaths(program, file) {
      target := shimtspath.PathKey(raw)
      if target == "" || target == importer {
        continue
      }
      source := program.GetSourceFileByPath(target)
      if source == nil || strings.HasPrefix(string(source.FileName()), "bundled:///") {
        continue
      }
      canonical := shimcompiler.ProgramPathKey(program, source.FileName())
      if canonical == "" || canonical == importer {
        continue
      }
      if _, dup := seen[canonical]; dup {
        continue
      }
      seen[canonical] = struct{}{}
      c.reverseRefs[canonical] = append(c.reverseRefs[canonical], importer)
    }
  }
  c.refsBuilt = true
}

func (c *typiaAnalysisCache) affectedFiles(prog *driver.Program, files []*shimast.SourceFile) map[shimtspath.PathKey]bool {
  affected := map[shimtspath.PathKey]bool{}
  queue := make([]shimtspath.PathKey, 0, len(c.pendingChanged))
  enqueue := func(path shimtspath.PathKey) {
    if path == "" || affected[path] {
      return
    }
    affected[path] = true
    queue = append(queue, path)
  }
  for path := range c.pendingChanged {
    enqueue(path)
  }
  for _, file := range files {
    path := shimcompiler.ProgramPathKey(prog.TSProgram, file.FileName())
    cached, ok := c.entries[path]
    if !ok || cached.file != file {
      enqueue(path)
    }
  }
  if len(queue) == 0 {
    return affected
  }
  c.ensureReverseRefs(prog.TSProgram)
  for head := 0; head < len(queue); head++ {
    current := queue[head]
    for _, importer := range c.reverseRefs[current] {
      enqueue(importer)
    }
  }
  for path := range c.wholeProgramFiles {
    affected[path] = true
  }
  return affected
}

// analyzeTypiaProgram answers an analysis-only run over a Program whose own
// diagnostics were clean: the linked program hooks' outcome, then typia's
// transform diagnostics. Its status is 3 when either fails and 0 otherwise.
//
// The emit lane learns the same answer by printing every file. Here typia's
// transformer runs over exactly the files that lane transforms, each in its own
// EmitContext, and its output is discarded unprinted. Neither the builtin script
// transformers, the linked emit transforms nor the printer report a TypeScript
// or typia diagnostic, so skipping them leaves the answer unchanged; the
// linked emit transforms are left out as ttsc's own analysis-only check leaves
// them out.
//
// typia's transformer rebuilds every ancestor of a rewritten call through the
// EmitContext's factory and writes nothing into a node it was given, so the
// Program's parsed ASTs stay as parsed and a resident host may keep the Program
// for its next request. Linked ProgramPlugins are different: ApplyLinkedPlugins
// rewrites those ASTs in place before typia reads them.
//
// The cost is one typia traversal per emitted source file over the Program the
// caller already loaded and diagnosed; the default-library classifier is
// registered for this call only.
func analyzeTypiaProgram(prog *driver.Program, settings buildSettings, out, errOut io.Writer) int {
  return analyzeTypiaProgramWithCache(prog, settings, nil, out, errOut)
}

// analyzeTypiaProgramWithCache is analyzeTypiaProgram with an optional resident
// cache. When cache is nil (one-shot check or a Program with a linked
// ProgramPlugin), every emitted file runs through typia's transformer. When
// cache is non-nil and already initialized for this Program lineage, only
// changed files, their transitive reverse-reference closure, and any
// whole-program-scanning files re-run; unaffected files reuse their cached
// diagnostics in Program order.
func analyzeTypiaProgramWithCache(
  prog *driver.Program,
  settings buildSettings,
  cache *typiaAnalysisCache,
  out, errOut io.Writer,
) int {
  registerTypiaDefaultLibraryClassifier(prog)
  defer schemametadata.MetadataDefaultLibrary_release(prog.Checker)
  if !settings.quiet {
    writeTypiaBuildSummary(out, settings, false)
  }
  // The emit lane reports a hook failure through the emit funnel, so its text
  // stays the same here.
  if err := prog.ApplyLinkedPlugins(); err != nil {
    fmt.Fprintf(errOut, "ttsc-typia build: emit failed: %v\n", err)
    return 3
  }
  if settings.rewriteMode != "typia" {
    if cache != nil {
      cache.analyzedLastRun = 0
    }
    return 0
  }
  files := typiaAnalysisFiles(prog)
  diagnostics := []typiaTransformDiagnostic{}
  if cache == nil {
    extras := nativecontext.ITypiaContext_Extras{
      Shared: &sync.Map{},
      AddDiagnostic: func(diag *nativecontext.ITypiaDiagnostic) int {
        diagnostics = append(diagnostics, typiaTransformDiagnosticFrom(diag))
        return len(diagnostics)
      },
    }
    for _, file := range files {
      nativetransform.Transform(prog, &settings.transformOptions, extras, shimprinter.NewEmitContext())(file)
    }
  } else {
    var affected map[shimtspath.PathKey]bool
    if cache.initialized {
      affected = cache.affectedFiles(prog, files)
    }
    analyzed := 0
    present := make(map[shimtspath.PathKey]struct{}, len(files))
    for _, file := range files {
      path := shimcompiler.ProgramPathKey(prog.TSProgram, file.FileName())
      present[path] = struct{}{}
      if !cache.initialized || affected[path] {
        fileDiags := []typiaTransformDiagnostic{}
        fileShared := &sync.Map{}
        fileExtras := nativecontext.ITypiaContext_Extras{
          Shared: fileShared,
          AddDiagnostic: func(diag *nativecontext.ITypiaDiagnostic) int {
            fileDiags = append(fileDiags, typiaTransformDiagnosticFrom(diag))
            return len(fileDiags)
          },
        }
        nativetransform.Transform(prog, &settings.transformOptions, fileExtras, shimprinter.NewEmitContext())(file)
        analyzed++
        cache.entries[path] = typiaCachedFileAnalysis{
          file:        file,
          diagnostics: fileDiags,
        }
        wholeProgram := false
        fileShared.Range(func(_, _ any) bool {
          wholeProgram = true
          return false
        })
        if wholeProgram {
          cache.wholeProgramFiles[path] = struct{}{}
        } else {
          delete(cache.wholeProgramFiles, path)
        }
      }
      diagnostics = append(diagnostics, cache.entries[path].diagnostics...)
    }
    for path := range cache.entries {
      if _, ok := present[path]; !ok {
        delete(cache.entries, path)
        delete(cache.wholeProgramFiles, path)
      }
    }
    cache.initialized = true
    clear(cache.pendingChanged)
    cache.analyzedLastRun = analyzed
  }
  if len(diagnostics) > 0 {
    writeTypiaTransformDiagnostics(errOut, diagnostics, settings.cwd)
    return 3
  }
  return 0
}

// typiaAnalysisFiles lists, in Program order, the files whose JavaScript the
// emit lane passes through typia's transformer: the compiler's emit selection
// with a JavaScript output path.
//
// The emit lane runs on a Program loaded with emitDeclarationOnly cleared, so
// the paths are computed with it cleared too; noEmit itself does not enter the
// selection. The lane's outDir containment guard is not repeated: an output can
// leave outDir only for a source outside rootDir, which TypeScript reports as
// TS6059, and this lane runs only on a Program without diagnostics.
func typiaAnalysisFiles(prog *driver.Program) []*shimast.SourceFile {
  program := prog.TSProgram
  options := program.Options().Clone()
  options.EmitDeclarationOnly = shimcore.TSFalse
  files := []*shimast.SourceFile{}
  for _, file := range shimcompiler.SourceFilesToEmit(program) {
    if shimcompiler.OutputPathsFor(file, options, program).JsFilePath() != "" {
      files = append(files, file)
    }
  }
  return files
}
