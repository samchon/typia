//go:build typia_native_internal
// +build typia_native_internal

package metadata

import (
  "testing"

  schemametadata "github.com/samchon/typia/packages/typia/native/core/schemas/metadata"
)

// TestSortObjectsEqualKeys verifies the sort does not swap objects with the same keys.
//
// @evidence contracts/testing.md#behavioral-verification Checks the order after a sort.
// @evidence contracts/testing.md#independent-expectations The input order is the expected order.
// @evidence contracts/testing.md#distinguishing-cases Two objects with the same keys, which the old comparator swapped.
// @evidence contracts/testing.md#execution-ownership Runs in process with the typia_native_internal tag.
func TestSortObjectsEqualKeys(t *testing.T) {
  meta := schemametadata.MetadataSchema_initialize()
  for _, name := range []string{"A", "B"} {
    meta.Objects = append(meta.Objects, schemametadata.MetadataObject_create(schemametadata.MetadataObject{
      Type: schemametadata.MetadataObjectType_create(schemametadata.MetadataObjectType{Name: name}),
    }))
  }
  Iterate_metadata_sort(struct {
    Collection *schemametadata.MetadataCollection
    Metadata   *schemametadata.MetadataSchema
  }{
    Collection: schemametadata.NewMetadataCollection(),
    Metadata:   meta,
  })
  if meta.Objects[0].Type.Name != "A" {
    t.Fatal("objects with the same keys were swapped")
  }
}
