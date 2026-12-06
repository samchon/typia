package helpers

import (
  "reflect"
  "testing"

  nativemetadata "github.com/samchon/typia/packages/typia/native/core/schemas/metadata"
)

// TestRandomJoinerTerminationRanks verifies finite construction strictly descends.
//
// Merely knowing that an owner has a finite inhabitant does not make every
// alternative safe at the cutoff: a wrapper can require the owner again.
//
// 1. Rank a leaf, a union owner and required object/tuple paths back to it.
// 2. Reverse collection order and require the same construction rounds.
// 3. Distinguish an escape-free cycle and retain nullable/container escapes.
//
// @evidence contracts/testing.md#behavioral-verification Calls TerminationRanks and UnsatisfiableRecursives on authored graphs; exact ranks distinguish a leaf, an owner-or-leaf union and indirect required paths, while escape-free cycles remain rejected.
// @evidence contracts/testing.md#independent-expectations A leaf needs one construction round, its union owner two and wrappers three. These literal ranks follow from the graph, not generated output. Reversed input must produce identical maps.
// @evidence contracts/testing.md#distinguishing-cases Includes empty input, nil entries, object and tuple cycles, nullable and container escapes, a nonrecursive tuple holding a recursive object, and unflagged object bridges that reach a recursive tuple. Array schema hints retain the original boundary at unflagged objects.
// @evidence contracts/testing.md#execution-ownership The same-package native Go runner invokes the analysis on in-memory metadata, with no compiler fixture or subprocess.
func TestRandomJoinerTerminationRanks(t *testing.T) {
  leaf := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Leaf"})
  owner := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Owner", Recursive: true})
  wrapper := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Wrapper", Recursive: true})
  stuck := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Stuck", Recursive: true})
  nullable := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Nullable", Recursive: true})
  container := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{Name: "Container", Recursive: true})
  property := func(value *nativemetadata.MetadataSchema) []*nativemetadata.MetadataProperty {
    key := nativemetadata.MetadataSchema_initialize()
    key.Constants = []*nativemetadata.MetadataConstant{{
      Type: "string", Values: []*nativemetadata.MetadataConstantValue{{Value: "next"}},
    }}
    return []*nativemetadata.MetadataProperty{{Key: key, Value: value}}
  }
  union := randomJoinerGuardObject(leaf)
  union.Objects = append(union.Objects, randomJoinerGuardObject(owner).Objects...)
  union.Objects = append(union.Objects, randomJoinerGuardObject(wrapper).Objects...)
  owner.Properties = property(union)
  wrapper.Properties = property(randomJoinerGuardObject(owner))
  stuck.Properties = property(randomJoinerGuardObject(stuck))
  nullableValue := randomJoinerGuardObject(nullable)
  nullableValue.Nullable = true
  nullable.Properties = property(nullableValue)
  container.Properties = property(randomJoinerGuardArraySchema(randomJoinerGuardObject(container), false))
  tuple := nativemetadata.MetadataTupleType_create(nativemetadata.MetadataTupleType{
    Name: "Tuple", Elements: []*nativemetadata.MetadataSchema{randomJoinerGuardObject(owner)},
  })
  stuckTuple := nativemetadata.MetadataTupleType_create(nativemetadata.MetadataTupleType{Name: "StuckTuple", Recursive: true})
  stuckTuple.Elements = []*nativemetadata.MetadataSchema{randomJoinerGuardTuple(stuckTuple)}
  objects := []*nativemetadata.MetadataObjectType{leaf, owner, wrapper, stuck, nullable, container, nil}
  tuples := []*nativemetadata.MetadataTupleType{tuple, stuckTuple, nil}
  expectedObjects := map[*nativemetadata.MetadataObjectType]int{leaf: 1, owner: 2, wrapper: 3, nullable: 1, container: 1}
  expectedTuples := map[*nativemetadata.MetadataTupleType]int{tuple: 3}
  for attempt := 0; attempt < 2; attempt++ {
    actualObjects, actualTuples := RandomJoiner.TerminationRanks(objects, tuples)
    if !reflect.DeepEqual(actualObjects, expectedObjects) || !reflect.DeepEqual(actualTuples, expectedTuples) {
      t.Fatalf("construction ranks = %v, %v; want %v, %v", actualObjects, actualTuples, expectedObjects, expectedTuples)
    }
    rejectedObjects, rejectedTuples := RandomJoiner.UnsatisfiableRecursives(objects, tuples)
    if !reflect.DeepEqual(rejectedObjects, map[*nativemetadata.MetadataObjectType]bool{stuck: true}) ||
      !reflect.DeepEqual(rejectedTuples, map[*nativemetadata.MetadataTupleType]bool{stuckTuple: true}) {
      t.Fatalf("unexpected rejected types: %v, %v", rejectedObjects, rejectedTuples)
    }
    for left, right := 0, len(objects)-1; left < right; left, right = left+1, right-1 {
      objects[left], objects[right] = objects[right], objects[left]
    }
    tuples[0], tuples[1] = tuples[1], tuples[0]
  }
  if !RandomJoiner.IsRecursiveTuple(tuple) || RandomJoiner.IsRecursiveTuple(nil) ||
    RandomJoiner.IsRecursiveTuple(&nativemetadata.MetadataTupleType{Elements: []*nativemetadata.MetadataSchema{randomJoinerGuardAtomic("string")}}) {
    t.Fatal("tuple recursion must include nested owners but not primitive or absent tuples")
  }
  bridge := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{
    Name: "Bridge", Properties: property(randomJoinerGuardTuple(stuckTuple)),
  })
  nested := nativemetadata.MetadataObjectType_create(nativemetadata.MetadataObjectType{
    Name: "Nested", Properties: property(randomJoinerGuardObject(bridge)),
  })
  if !RandomJoiner.IsRecursiveObject(bridge) || !RandomJoiner.IsRecursiveObject(nested) ||
    RandomJoiner.IsRecursiveObject(leaf) || RandomJoiner.IsRecursiveObject(nil) {
    t.Fatal("unflagged object bridges must retain recursion through their tuple members")
  }
  if RandomJoiner.IsRecursiveArray(randomJoinerGuardArray(randomJoinerGuardObject(bridge), false)) ||
    !RandomJoiner.IsRecursiveArray(randomJoinerGuardArray(randomJoinerGuardObject(owner), false)) {
    t.Fatal("array schema hints must keep their original object boundaries")
  }
  emptyObjects, emptyTuples := RandomJoiner.TerminationRanks(nil, nil)
  if len(emptyObjects) != 0 || len(emptyTuples) != 0 {
    t.Fatal("an empty collection must have no construction ranks")
  }
}
