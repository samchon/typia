import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

/**
 * Verifies finite union escapes enforce strict optional property omission.
 *
 * Exact optional emission removes undefined from an included property's schema.
 * A lower-ranked optional bridge must therefore omit its recursive property at
 * the cutoff even when the boolean callback always requests inclusion.
 *
 * 1. Run direct and repeated factory draws with both strict-optional predicates.
 * 2. Change each predicate alone and require the same independently counted bound.
 * 3. Retain early choices, nullable and explicit-undefined escapes, and unrelated
 *    optional properties beyond the cutoff.
 *
 * @evidence contracts/testing.md#behavioral-verification The fixture executes random and createRandom with a picker that would reach a deeper leaf without cutoff narrowing. It counts seven owners and checks the selected bridge ends, then checks tuple bridges and optional-only chains. Strict mode requires an absent key rather than an included undefined value.
 * @evidence contracts/testing.md#independent-expectations Depth zero through five may recurse; depth six must escape. Seven owners followed by an empty bridge and seven tuples followed by an empty bridge follow from those edges, independently of typia.assert. Nullable and explicit-undefined properties retain their existing terminal values.
 * @evidence contracts/testing.md#distinguishing-cases Both option predicates, each one-predicate negative twin, direct and repeated factories, always-include and early-omit callbacks, unflagged tuple bridges, explicit undefined, nullable recursion and nonrecursive optional strings retain separate assertions.
 * @evidence contracts/testing.md#execution-ownership DynamicExecutor discovers this schema E2E case. One ttsx child per compiler-option combination executes the shared authored fixture through the installed native transformer.
 * @evidence contracts/e2e.md#necessary-boundary Real compiler options, metadata optionality, native emission and runtime property inclusion must agree. AST presence alone cannot prove that a forced lower-ranked branch terminates or omits a forbidden undefined value.
 * @evidence contracts/e2e.md#shared-execution All three modes share one fixture directory, installed dependencies and the content-keyed plugin. Separate project executions are necessary because compiler and transform options change emitted code; no consumer install or independent native build is added.
 * @evidence contracts/e2e.md#state-isolation-and-reuse-validity The temporary directory is removed in finally. Each child owns its module state, and the fixture resets its picker before direct and repeated factory calls without changing globals.
 * @evidence contracts/e2e.md#preserved-coverage The existing finite-union and bridge regressions remain unchanged. This case adds the strict-optional mode and its option and property-shape boundaries.
 */
export const test_random_recursive_union_cutoff_optional = (): void => {
  const root = fs.mkdtempSync(path.join(process.cwd(), ".random-optional-"));
  const launcher = path.join(
    path.dirname(require.resolve("ttsc/package.json")),
    "lib/launcher/ttsx.js",
  );
  try {
    fs.copyFileSync(
      path.join(process.cwd(), "fixtures/random-optional-cutoff/index.ts.txt"),
      path.join(root, "index.ts"),
    );
    for (const [exact, undefinedOption] of [
      [true, false],
      [true, true],
      [false, false],
    ]) {
      fs.writeFileSync(
        path.join(root, "tsconfig.json"),
        JSON.stringify({
          extends: "../tsconfig.json",
          compilerOptions: {
            rootDir: ".",
            exactOptionalPropertyTypes: exact,
            plugins: [
              { transform: "typia/lib/transform", undefined: undefinedOption },
            ],
          },
          include: ["index.ts"],
        }),
      );
      execFileSync(
        process.execPath,
        [launcher, "index.ts", String(exact && !undefinedOption)],
        { cwd: root, encoding: "utf8", timeout: 120_000 },
      );
    }
  } finally {
    fs.rmSync(root, { recursive: true });
  }
};
