import { createRequire } from "node:module";
import path from "node:path";
import type { ITtscPlugin, ITtscPluginFactoryContext } from "ttsc";

/**
 * Describe typia's native transform to ttsc.
 *
 * Ttsc loads this file as an ES module, where `require` is unavailable, so a
 * resolver is anchored on the consuming project to find typia's own package
 * root. The returned descriptor names the plugin and the Go command under
 * `native/cmd/ttsc-typia`; the transform itself is not written in TypeScript.
 * No file is read outside the module graph. Ttsc records the package
 * resolution, so an empty hostInputHashes declaration permits safe descriptor
 * replay. The native build host supplies generation-owned input observations
 * and compiler-owned output provenance for ttsc's checked runtime reuse
 * protocol. Its only variable reads outside ttsc's own namespace go through the
 * program's recorded `Env`, so it declares `environmentInputs` and ttsc keys
 * its outputs by the variables it read instead of the whole environment. The
 * host also answers `check-serve`, so it declares `residentCheck` and a `ttsc
 * --noEmit --watch` keeps one typia process and its program across saves.
 * Because typia injects no source preamble before parsing and supports both
 * check observations and linked workspace checks on its shared program, it
 * declares `preservesCheckSources`, `checkObservations`, and
 * `workspaceProjectChecks` so ttsc can link check plugins into the same host
 * process.
 *
 * @param context Plugin factory context of ttsc
 *
 * @returns Plugin descriptor
 *
 * @evidence contracts/common.md#principled-implementation The ttsc loader runs this file as an ES module where `require` is absent, so the function builds a CommonJS resolver anchored at the consuming project and resolves typia's own `package.json`, whose directory holds the native sources. No external file is read; ttsc records that module lookup and invalidates descriptor replay when its module graph or factory inputs change. The descriptor names the plugin and Go command under `native/cmd/ttsc-typia`, and declares only the native protocols and source-preservation guarantees that command actually implements.
 * @evidence contracts/common.md#clear-and-simple-design One function returns the plugin name, Go source, supported native protocols and external-input declaration; the default export repeats the same function for loaders that read it.
 * @evidence contracts/common.md#prohibited-implementation-shortcuts The package root comes from the installed typia through the supported resolver and not from path substrings, so it works for npm consumers and workspaces alike; the transform itself stays in Go.
 * @evidence contracts/common.md#meaningful-documentation A comment explains the purpose, the ESM resolution reason and the descriptor.
 */
export function createTtscPlugin(
  context: ITtscPluginFactoryContext,
): ITtscPlugin {
  // ttsc loads this descriptor as ESM, where the ambient `require` is
  // unavailable; anchor a CJS resolver on the consuming project to locate
  // typia's own package root (not the project root, which has no `native/`).
  const requireFrom = createRequire(
    path.join(context.projectRoot, "package.json"),
  );
  const root: string = path.dirname(requireFrom.resolve("typia/package.json"));
  return {
    name: "typia",
    source: path.resolve(root, "native", "cmd", "ttsc-typia"),
    hostInputHashes: {},
    capabilities: {
      preservesCheckSources: true,
      checkObservations: true,
      emitObservations: true,
      emitProvenance: true,
      environmentInputs: true,
      residentCheck: true,
      workspaceProjectChecks: true,
    },
  };
}

export default createTtscPlugin;
