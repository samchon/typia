import { TestEquality } from "@typia/template/equality";
import typia, { IRandomGenerator } from "typia";

/**
 * Verifies a finite union escape overrides recursive picking after the cutoff.
 *
 * The default picker can choose the owner repeatedly, so one random draw does
 * not establish a depth bound. A stateful picker forces nine recursive choices
 * before allowing a leaf, keeping the unfixed generator finite but too deep.
 *
 * 1. Force the recursive variant through the supported lazy pick callback.
 * 2. Count owner nodes independently and separately check the generated type.
 * 3. Repeat with a reusable factory and an immediate finite choice.
 * 4. Exercise indirect object/tuple paths, primitive leaves and multiple escapes.
 * 5. Keep nonrecursive union selection and the nullable cutoff unchanged.
 *
 * @evidence contracts/testing.md#behavioral-verification Direct and factory calls cap forced recursive choices, retain the pick receiver and execute one selected leaf. Independent traversals also check indirect and mutual object cycles, tuple wrappers, tuple owners, primitive leaves and selection among multiple finite alternatives.
 * @evidence contracts/testing.md#independent-expectations The established cutoff allows depth zero through five to recurse and forces an escape at depth six: seven direct owners or four owners separated by required wrappers. Handwritten traversals are independent of the correlated typia.assert postcondition.
 * @evidence contracts/testing.md#distinguishing-cases Immediate escape, repeated factory calls, two finite alternatives and a nonrecursive union at exhausted depth distinguish cutoff enforcement from ignoring callbacks, retaining state or narrowing every union. A mutual cycle requires progress through a recursive but lower-ranked branch, not just removal of recursive flags.
 * @evidence contracts/testing.md#execution-ownership DynamicExecutor discovers this exported schema feature; its local callback and traversal belong to this case.
 * @evidence contracts/e2e.md#necessary-boundary The real native transformer must connect TypeScript union metadata to lazy runtime selection; helper AST inspection alone cannot establish the returned depth or type validity.
 * @evidence contracts/e2e.md#shared-execution All calls share the schema runner and its content-keyed native plugin preparation, with no separate consumer installation or host.
 * @evidence contracts/e2e.md#state-isolation-and-reuse-validity Each direct call gets a fresh generator and factory calls explicitly reset their own counter; no global random source is replaced.
 * @evidence contracts/e2e.md#preserved-coverage Existing nullable, optional and container tests remain unchanged; this case adds deterministic finite-object union coverage.
 */
export const test_random_recursive_union_cutoff = (): void => {
  const generator = makeGenerator();
  let leaves: number = 0;
  generator.string = () => {
    ++leaves;
    return "leaf";
  };
  const value = typia.random<IOwner>(generator);
  typia.assert<IOwner>(value);
  TestEquality.equals("random owner depth", depth(value), 7);
  TestEquality.equals("pre-cutoff picker calls", generator.calls, 6);
  TestEquality.equals("only the selected leaf executes", leaves, 1);

  const create = typia.createRandom<IOwner>(generator);
  for (let i = 0; i < 2; ++i) {
    generator.calls = 0;
    const repeated = create();
    typia.assert<IOwner>(repeated);
    TestEquality.equals("factory owner depth", depth(repeated), 7);
    TestEquality.equals("factory picker calls", generator.calls, 6);
  }

  const early = typia.random<IOwner>({ pick: (candidates) => candidates[0]! });
  typia.assert<IOwner>(early);
  TestEquality.equals("early leaf remains selectable", depth(early), 1);

  const indirect = typia.random<IIndirectOwner>(makeGenerator());
  typia.assert<IIndirectOwner>(indirect);
  let current: IIndirectOwner = indirect;
  let owners: number = 1;
  while ("owner" in current.next) {
    current = current.next.owner;
    ++owners;
  }
  TestEquality.equals("required wrapper cannot escape", owners, 4);

  const mutual = typia.random<IMutualOwner>(makeGenerator());
  typia.assert<IMutualOwner>(mutual);
  let mutualNode: IMutualOwner = mutual;
  let mutualOwners: number = 1;
  while ("owner" in mutualNode.next) {
    mutualNode = mutualNode.next.owner;
    ++mutualOwners;
  }
  TestEquality.equals(
    "mutual recursion takes the decreasing path",
    mutualOwners,
    4,
  );
  TestEquality.equals(
    "mutual recursion reaches a leaf",
    "value" in mutualNode.next.next,
    true,
  );

  const primitive = typia.random<IPrimitiveOwner>(makeGenerator());
  typia.assert<IPrimitiveOwner>(primitive);
  let primitiveNode: IPrimitiveOwner | string = primitive;
  let primitiveOwners: number = 0;
  while (typeof primitiveNode !== "string") {
    ++primitiveOwners;
    primitiveNode = primitiveNode.next;
  }
  TestEquality.equals("primitive escape", primitiveOwners, 7);

  const tuple = typia.random<ITupleOwner>(makeGenerator(0));
  typia.assert<ITupleOwner>(tuple);
  let tupleNode: ITupleOwner = tuple;
  let tupleOwners: number = 1;
  while (Array.isArray(tupleNode.next)) {
    tupleNode = tupleNode.next[0];
    ++tupleOwners;
  }
  TestEquality.equals("tuple wrapper cannot escape", tupleOwners, 7);

  const recursiveTuple = typia.random<IRecursiveTuple>(makeGenerator());
  typia.assert<IRecursiveTuple>(recursiveTuple);
  let tupleValue: IRecursiveTuple | string = recursiveTuple;
  let tuples: number = 0;
  while (typeof tupleValue !== "string") {
    ++tuples;
    tupleValue = tupleValue[0];
  }
  TestEquality.equals("recursive tuple owner takes a finite escape", tuples, 7);

  let multipleCalls: number = 0;
  const multiple = typia.random<IMultipleLeaves>({
    pick: (candidates) => candidates[multipleCalls++ < 9 ? 1 : 0]!,
  });
  typia.assert<IMultipleLeaves>(multiple);
  let multipleNode: IMultipleLeaves | ILeaf | { id: number } = multiple;
  let multipleOwners: number = 0;
  while ("next" in multipleNode) {
    ++multipleOwners;
    multipleNode = multipleNode.next;
  }
  TestEquality.equals(
    "multiple finite alternatives stop recursion",
    multipleOwners,
    7,
  );
  TestEquality.equals(
    "picker selects among remaining finite alternatives",
    "id" in multipleNode,
    true,
  );
  TestEquality.equals("finite selection remains lazy", multipleCalls, 7);

  const independent = typia.random<IIndependentUnion>({
    pick: (candidates) => candidates[1]!,
  });
  typia.assert<IIndependentUnion>(independent);
  let independentNode: IIndependentUnion | null = independent;
  let independentOwners: number = 0;
  while (independentNode !== null) {
    ++independentOwners;
    TestEquality.equals(
      "nonrecursive union still uses the picker",
      "nested" in independentNode.choice,
      true,
    );
    independentNode = independentNode.next;
  }
  TestEquality.equals("nullable cutoff unchanged", independentOwners, 7);
};

interface IOwner {
  next: ILeaf | IOwner;
}
interface ILeaf {
  value: string;
}

interface IIndirectOwner {
  next: ILeaf | { owner: IIndirectOwner };
}
interface IMutualOwner {
  next: { next: ILeaf | IMutualOwner } | { owner: IMutualOwner };
}
interface IPrimitiveOwner {
  next: string | IPrimitiveOwner;
}
interface ITupleOwner {
  next: ILeaf | [ITupleOwner];
}
type IRecursiveTuple = [string | IRecursiveTuple];
interface IMultipleLeaves {
  next: ILeaf | { id: number } | IMultipleLeaves;
}
interface IIndependentUnion {
  next: IIndependentUnion | null;
  choice: { value: string } | { nested: { value: string } };
}

const depth = (node: IOwner | ILeaf): number =>
  "next" in node ? 1 + depth(node.next) : 0;

const makeGenerator = (
  recursiveIndex: number = 1,
): Partial<IRandomGenerator> & { calls: number } => ({
  calls: 0,
  pick<T>(this: { calls: number }, candidates: T[]): T {
    return candidates[this.calls++ < 9 ? recursiveIndex : 1 - recursiveIndex]!;
  },
});
