import { TestEquality } from "@typia/template/equality";
import typia, { IRandomGenerator } from "typia";

/**
 * Verifies tuple recursion keeps its cutoff through an object union escape.
 *
 * Object recursion metadata stops at recursive tuples. A bridge can therefore
 * belong to the cycle without its own recursive flag; inheriting the tuple's
 * exhausted depth must still force the bridge to choose its finite leaf.
 *
 * 1. Force tuple choices before taking the bridge at the cutoff.
 * 2. Also select a bridge before the cutoff and return to the tuple.
 * 3. Count tuples and bridges independently through direct and repeated factories.
 * 4. Detect recursion through a sibling object union with no flagged object.
 * 5. Preserve an immediate bridge and leaf choice before the cutoff.
 *
 * @evidence contracts/testing.md#behavioral-verification Direct and repeated factory calls retain depth across a tuple-to-object-to-tuple path and force the object leaf at exhaustion. Independent counts distinguish a reset from a terminating bridge.
 * @evidence contracts/testing.md#independent-expectations Depth zero through five may recurse, while depth six must escape. A late bridge gives seven tuples and one bridge; an earlier bridge consumes one step, giving six tuples and two bridges. Alternating tuple/object steps allow four tuples before the sibling union must choose its leaf.
 * @evidence contracts/testing.md#distinguishing-cases A bridge selected before exhaustion checks tuple depth propagation separately from cutoff selection. An immediate leaf remains selectable, and two factory calls reset only the local picker counter.
 * @evidence contracts/testing.md#execution-ownership DynamicExecutor discovers the exported schema feature; the local picker and traversal belong to this case.
 * @evidence contracts/e2e.md#necessary-boundary Real metadata classification and native emission must connect to the runtime helpers; rank analysis alone cannot expose a missing guard or reset depth argument.
 * @evidence contracts/e2e.md#shared-execution All inputs reuse the schema runner and content-keyed native plugin without a separate consumer or host.
 * @evidence contracts/e2e.md#state-isolation-and-reuse-validity Each scenario owns its generator and resets the call counter before each factory draw; no global random source is modified.
 * @evidence contracts/e2e.md#preserved-coverage The adjacent union cutoff case retains object, tuple, primitive, mutual-cycle and nonrecursive-union checks; this case adds the object bridge that lacks a recursive metadata flag.
 */
export const test_random_recursive_union_cutoff_bridge = (): void => {
  for (const early of [false, true]) {
    const generator: Partial<IRandomGenerator> & { calls: number } = {
      calls: 0,
      pick<T>(this: { calls: number }, candidates: T[]): T {
        const call: number = this.calls++;
        return candidates[(early && call === 0) || call >= 24 ? 1 : 0]!;
      },
    };
    const create = typia.createRandom<ITuple>(generator);
    for (let run = 0; run < 3; ++run) {
      generator.calls = 0;
      const value = run === 0 ? typia.random<ITuple>(generator) : create();
      typia.assert<ITuple>(value);
      TestEquality.equals(
        `bridge counts ${early}/${run}`,
        count(value),
        early ? { tuples: 6, bridges: 2 } : { tuples: 7, bridges: 1 },
      );
      TestEquality.equals(
        "pre-cutoff choices remain available",
        generator.calls,
        6,
      );
    }
  }
  let wrappedCalls: number = 0;
  const wrapped = typia.random<{ nested: { tuple: ITuple } }>({
    pick: (candidates) => candidates[wrappedCalls++ < 24 ? 0 : 1]!,
  });
  TestEquality.equals(
    "nonrecursive wrappers do not consume tuple depth",
    count(wrapped.nested.tuple),
    {
      tuples: 7,
      bridges: 1,
    },
  );

  const siblingGenerator = {
    calls: 0,
    pick<T>(this: { calls: number }, candidates: T[]): T {
      return candidates[this.calls++ < 24 ? 1 : 0]!;
    },
  };
  const createSibling = typia.createRandom<ISiblingTuple>(siblingGenerator);
  for (let run = 0; run < 3; ++run) {
    siblingGenerator.calls = 0;
    let sibling =
      run === 0
        ? typia.random<ISiblingTuple>(siblingGenerator)
        : createSibling();
    typia.assert<ISiblingTuple>(sibling);
    let tuples: number = 1;
    while ("next" in sibling[1]) {
      TestEquality.equals(
        "unselected tuple remains lazy",
        "value" in sibling[0],
        true,
      );
      sibling = sibling[1].next;
      ++tuples;
    }
    TestEquality.equals("sibling bridge cannot bypass the cutoff", tuples, 4);
    TestEquality.equals(
      "sibling choices before the cutoff",
      siblingGenerator.calls,
      6,
    );
  }

  const earlyLeaf = typia.random<ITuple>({
    pick: (candidates) => candidates[1]!,
  });
  typia.assert<ITuple>(earlyLeaf);
  TestEquality.equals("immediate escape", count(earlyLeaf), {
    tuples: 1,
    bridges: 1,
  });
};

type ISiblingTuple = [ISiblingTuple | ILeaf, { next: ISiblingTuple } | ILeaf];
type ITuple = [ITuple | IBridge];
interface IBridge {
  next: ITuple | ILeaf;
}
interface ILeaf {
  value: string;
}

const count = (value: ITuple): { tuples: number; bridges: number } => {
  let current: ITuple | IBridge | ILeaf = value;
  let tuples: number = 0;
  let bridges: number = 0;
  while (Array.isArray(current) || "next" in current) {
    if (Array.isArray(current)) {
      ++tuples;
      current = current[0];
    } else {
      ++bridges;
      current = current.next;
    }
  }
  return { tuples, bridges };
};
