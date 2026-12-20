package programmers

import (
  "fmt"
  "math"
  "reflect"
  "sort"
  "strconv"
  "strings"

  shimast "github.com/microsoft/typescript-go/shim/ast"
  shimchecker "github.com/microsoft/typescript-go/shim/checker"
  shimprinter "github.com/microsoft/typescript-go/shim/printer"
  nativecontext "github.com/samchon/typia/packages/typia/native/core/context"
  nativefactories "github.com/samchon/typia/packages/typia/native/core/factories"
  nativehelpers "github.com/samchon/typia/packages/typia/native/core/programmers/helpers"
  nativeinternal "github.com/samchon/typia/packages/typia/native/core/programmers/internal"
  nativeiterate "github.com/samchon/typia/packages/typia/native/core/programmers/iterate"
  schemametadata "github.com/samchon/typia/packages/typia/native/core/schemas/metadata"
)

type randomProgrammerNamespace struct{}

var RandomProgrammer = randomProgrammerNamespace{}

// RandomProgrammer_IProps is the input of Write for the random generator:
// Context (the transform context), Modulo (the call's callee expression), Type
// (the type to generate for), Name (an optional type name) and Init (the
// optional initializer of the generator parameter).
//
// @evidence contracts/common.md#principled-implementation Write needs the transform context, the call's callee expression, the type to generate for, an optional type name and the optional initializer of the generator parameter, and the record carries them in one argument.
// @evidence contracts/common.md#clear-and-simple-design A flat argument record of 5 fields.
// @evidence contracts/common.md#prohibited-implementation-shortcuts A data record.
// @evidence contracts/common.md#meaningful-documentation The doc names each field.
type RandomProgrammer_IProps struct {
  Context nativecontext.ITypiaContext
  Modulo  *shimast.Node
  Type    *shimchecker.Type
  Name    *string
  Init    *shimast.Node
}

// RandomProgrammer_IDecomposeProps is the input of Decompose for the random
// generator: Context (the transform context), Functor (the collector of the
// helper functions that the generator emits), Type (the type to generate for),
// Name (an optional type name) and Init (the optional initializer of the
// generator parameter).
//
// @evidence contracts/common.md#principled-implementation Decompose needs the transform context, the collector of the helper functions that the generator emits, the type to generate for, an optional type name and the optional initializer of the generator parameter, and the record carries them in one argument.
// @evidence contracts/common.md#clear-and-simple-design A flat argument record of 5 fields.
// @evidence contracts/common.md#prohibited-implementation-shortcuts A data record.
// @evidence contracts/common.md#meaningful-documentation The doc names each field.
type RandomProgrammer_IDecomposeProps struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Type    *shimchecker.Type
  Name    *string
  Init    *shimast.Node
}

type randomProgrammer_IExplore struct {
  Function    bool
  Recursive   bool
  Object      *schemametadata.MetadataObjectType
  Tuple       *schemametadata.MetadataTupleType
  ObjectRanks map[*schemametadata.MetadataObjectType]int
  TupleRanks  map[*schemametadata.MetadataTupleType]int
}

type randomProgrammer_decodeProps struct {
  Context  nativecontext.ITypiaContext
  Functor  *nativehelpers.FunctionProgrammer
  Explore  randomProgrammer_IExplore
  Metadata *schemametadata.MetadataSchema
}

type randomProgrammer_decodeAtomicProps struct {
  Context nativecontext.ITypiaContext
  Atomic  *schemametadata.MetadataAtomic
}

type randomProgrammer_decodeArrayProps struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Array   *schemametadata.MetadataArray
}

type randomProgrammer_decodeTupleProps struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Tuple   *schemametadata.MetadataTuple
}

type randomProgrammer_decodeObjectProps struct {
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Object  *schemametadata.MetadataObjectType
  Emit    *shimprinter.EmitContext
}

const (
  randomProgrammer_PREFIX_OBJECT = "_ro"
  randomProgrammer_PREFIX_ARRAY  = "_ra"
  randomProgrammer_PREFIX_TUPLE  = "_rt"
)

func (randomProgrammerNamespace) Decompose(props RandomProgrammer_IDecomposeProps) nativeinternal.FeatureProgrammer_IDecomposed {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  collection := schemametadata.NewMetadataCollection()
  result := nativefactories.MetadataFactory.Analyze(nativefactories.MetadataFactory_IProps{
    Checker: props.Context.Checker,
    Options: nativefactories.MetadataFactory_IOptions{
      Escape:   false,
      Constant: true,
      Absorb:   true,
      Validate: RandomProgrammer.Validate,
    },
    Components: collection,
    Type:       props.Type,
  })
  if result.Success == false {
    panic(nativecontext.TransformerError_from(struct {
      Code   string
      Errors []nativecontext.TransformerError_MetadataFactory_IError
    }{
      Code:   props.Functor.Method,
      Errors: randomProgrammer_errors(result.Errors),
    }))
  }
  functions := map[string]*shimast.Node{}
  for i, stmt := range randomProgrammer_write_object_functions(struct {
    Context    nativecontext.ITypiaContext
    Functor    *nativehelpers.FunctionProgrammer
    Collection *schemametadata.MetadataCollection
  }{Context: props.Context, Functor: props.Functor, Collection: collection}) {
    functions[randomProgrammer_prefix_object(i)] = stmt
  }
  for i, stmt := range randomProgrammer_write_array_functions(struct {
    Context    nativecontext.ITypiaContext
    Functor    *nativehelpers.FunctionProgrammer
    Collection *schemametadata.MetadataCollection
  }{Context: props.Context, Functor: props.Functor, Collection: collection}) {
    functions[randomProgrammer_prefix_array(i)] = stmt
  }
  for i, stmt := range randomProgrammer_write_tuple_functions(struct {
    Context    nativecontext.ITypiaContext
    Functor    *nativehelpers.FunctionProgrammer
    Collection *schemametadata.MetadataCollection
  }{Context: props.Context, Functor: props.Functor, Collection: collection}) {
    functions[randomProgrammer_prefix_tuple(i)] = stmt
  }

  randomGeneratorType := f.NewTypeReferenceNode(
    f.NewIdentifier("Partial"),
    f.NewNodeList([]*shimast.Node{
      randomProgrammer_import_type(props.Context, nativecontext.ImportProgrammer_TypeProps{
        File: "typia",
        Name: "IRandomGenerator",
      }),
    }),
  )
  init := props.Init
  if init == nil {
    init = f.NewToken(shimast.KindQuestionToken)
  }
  // A caller's initializer can itself be named generator. A generated binding
  // prevents its default expression from resolving to this parameter's TDZ.
  generatorEmit := props.Context.Emit
  if generatorEmit == nil {
    generatorEmit = shimprinter.NewEmitContext()
  }
  generator := generatorEmit.Factory.NewUniqueName("generator")
  resolvedType := randomProgrammer_import_type(props.Context, nativecontext.ImportProgrammer_TypeProps{
    File: "typia",
    Name: "Resolved",
    Arguments: []*shimast.TypeNode{
      randomProgrammer_type_reference(props.Context, props.Type, props.Name),
    },
  })
  return nativeinternal.FeatureProgrammer_IDecomposed{
    Functions: functions,
    Statements: []*shimast.Node{
      nativefactories.StatementFactory.Mut(nativefactories.StatementFactory_MutProps{
        Name: "_generator",
        Type: f.NewUnionTypeNode(f.NewNodeList([]*shimast.Node{
          randomGeneratorType,
          f.NewTypeReferenceNode(f.NewIdentifier("undefined"), nil),
        })),
      }, props.Context.Emit),
    },
    Arrow: f.NewArrowFunction(
      nil,
      nil,
      f.NewNodeList([]*shimast.Node{
        nativefactories.IdentifierFactory.Parameter(generator.Clone(generatorEmit.Factory), randomGeneratorType, init, props.Context.Emit),
      }),
      resolvedType,
      nil,
      f.NewToken(shimast.KindEqualsGreaterThanToken),
      f.NewBlock(f.NewNodeList([]*shimast.Node{
        f.NewExpressionStatement(f.NewBinaryExpression(
          nil,
          f.NewIdentifier("_generator"),
          nil,
          f.NewToken(shimast.KindEqualsToken),
          generator.Clone(generatorEmit.Factory),
        )),
        f.NewReturnStatement(randomProgrammer_decode(randomProgrammer_decodeProps{
          Context: props.Context,
          Functor: props.Functor,
          Explore: randomProgrammer_IExplore{
            Function:  false,
            Recursive: false,
          },
          Metadata: result.Data,
        })),
      }), true),
    ),
  }
}

func (randomProgrammerNamespace) Write(props RandomProgrammer_IProps) *shimast.Node {
  functor := nativehelpers.NewFunctionProgrammer(randomProgrammer_method_text(props.Modulo), props.Context.Emit)
  result := RandomProgrammer.Decompose(RandomProgrammer_IDecomposeProps{
    Context: props.Context,
    Functor: functor,
    Type:    props.Type,
    Name:    props.Name,
    Init:    props.Init,
  })
  return nativeinternal.FeatureProgrammer.WriteDecomposed(nativeinternal.FeatureProgrammer_WriteDecomposedProps{Emit: props.Context.Emit,
    Modulo:  props.Modulo,
    Functor: functor,
    Result:  result,
  })
}

func (randomProgrammerNamespace) Validate(props struct {
  Metadata *schemametadata.MetadataSchema
  Explore  nativefactories.MetadataFactory_IExplore
  Top      *schemametadata.MetadataSchema
}) []string {
  output := []string{}
  for _, native := range props.Metadata.Natives {
    if native.Name == "WeakSet" {
      output = append(output, "WeakSet is not supported.")
      break
    }
    if native.Name == "WeakMap" {
      output = append(output, "WeakMap is not supported.")
      break
    }
  }
  return output
}

func randomProgrammer_find_positive_min_items(tags [][]schemametadata.IMetadataTypeTag) *schemametadata.IMetadataTypeTag {
  for _, row := range tags {
    for _, tag := range row {
      if tag.Kind == "minItems" && randomProgrammer_is_positive_min_items_tag(tag) {
        copied := tag
        return &copied
      }
    }
  }
  return nil
}

func randomProgrammer_is_positive_min_items_tag(tag schemametadata.IMetadataTypeTag) bool {
  if randomProgrammer_is_positive_numeric(tag.Value) {
    return true
  }
  if schema, ok := tag.Schema.(map[string]any); ok {
    return randomProgrammer_is_positive_numeric(schema["minItems"])
  }
  return false
}

func randomProgrammer_is_positive_numeric(value any) bool {
  if value == nil {
    return false
  }
  rv := reflect.ValueOf(value)
  switch rv.Kind() {
  case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
    return rv.Int() > 0
  case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
    return rv.Uint() > 0
  case reflect.Float32, reflect.Float64:
    return rv.Float() > 0
  case reflect.String:
    parsed, err := strconv.ParseFloat(rv.String(), 64)
    return err == nil && parsed > 0
  default:
    return false
  }
}

func randomProgrammer_write_object_functions(props struct {
  Context    nativecontext.ITypiaContext
  Functor    *nativehelpers.FunctionProgrammer
  Collection *schemametadata.MetadataCollection
}) []*shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  output := []*shimast.Node{}
  objectRanks, tupleRanks := nativehelpers.RandomJoiner.TerminationRanks(props.Collection.Objects(), props.Collection.Tuples())
  for i, obj := range props.Collection.Objects() {
    index := i
    object := obj
    if object.Recursive && objectRanks[object] == 0 {
      panic(nativecontext.NewTransformerError(nativecontext.TransformerError_IProps{
        Code:    props.Functor.Method,
        Message: fmt.Sprintf("recursive type %q cannot be randomly generated because the recursion never terminates; give it a nullable, optional, or array/set/map escape.", object.Name),
      }))
    }
    output = append(output, nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{
      Name: randomProgrammer_prefix_object(index),
      Value: f.NewArrowFunction(
        nil,
        nil,
        f.NewNodeList([]*shimast.Node{
          nativefactories.IdentifierFactory.Parameter("_recursive", nativefactories.TypeFactory.Keyword("boolean", props.Context.Emit), f.NewIdentifier(fmt.Sprint(object.Recursive)), props.Context.Emit),
          nativefactories.IdentifierFactory.Parameter("_depth", nativefactories.TypeFactory.Keyword("number", props.Context.Emit), nativefactories.ExpressionFactory.Number(0, props.Context.Emit), props.Context.Emit),
        }),
        nativefactories.TypeFactory.Keyword("any", props.Context.Emit),
        nil,
        f.NewToken(shimast.KindEqualsGreaterThanToken),
        nativehelpers.RandomJoiner.Object(nativehelpers.RandomJoiner_ObjectProps{
          Decode: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
            return randomProgrammer_decode(randomProgrammer_decodeProps{
              Context: props.Context,
              Functor: props.Functor,
              Explore: randomProgrammer_IExplore{
                Recursive:   object.Recursive,
                Function:    true,
                Object:      object,
                ObjectRanks: objectRanks,
                TupleRanks:  tupleRanks,
              },
              Metadata: metadata,
            })
          },
          StrictOptionalUndefined: func(metadata *schemametadata.MetadataSchema) bool {
            return nativehelpers.OptionPredicator.StrictOptionalUndefined(props.Context, metadata)
          },
          OptionalProperty: func(metadata *schemametadata.MetadataSchema) bool {
            return nativehelpers.OptionPredicator.ExactOptionalProperty(props.Context, metadata)
          },
          Optional: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
            condition := f.NewCallExpression(
              randomProgrammer_coalesce(props.Context, "boolean", "randomBoolean"),
              nil,
              nil,
              nil,
              shimast.NodeFlagsNone,
            )
            // Strict optional inclusion removes the undefined escape from the
            // value decoder, so omission must enforce that escape instead.
            if nativehelpers.OptionPredicator.StrictOptionalUndefined(props.Context, metadata) &&
              !metadata.Nullable && randomProgrammer_has_recursive_alternative(metadata) {
              return f.NewBinaryExpression(
                nil,
                f.NewBinaryExpression(
                  nil,
                  nativefactories.ExpressionFactory.Number(nativehelpers.RandomJoiner_RECURSION_CUTOFF, props.Context.Emit),
                  nil,
                  f.NewToken(shimast.KindGreaterThanEqualsToken),
                  f.NewIdentifier("_depth"),
                ),
                nil,
                f.NewToken(shimast.KindAmpersandAmpersandToken),
                condition,
              )
            }
            return condition
          },
          Object: object,
          Emit:   props.Context.Emit,
        }),
      ),
    }, props.Context.Emit))
  }
  return output
}

func randomProgrammer_write_array_functions(props struct {
  Context    nativecontext.ITypiaContext
  Functor    *nativehelpers.FunctionProgrammer
  Collection *schemametadata.MetadataCollection
}) []*shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  output := []*shimast.Node{}
  for _, array := range props.Collection.Arrays() {
    if array.Recursive == false {
      continue
    }
    index := 0
    if array.Index != nil {
      index = *array.Index
    }
    array := array
    output = append(output, nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{
      Name: randomProgrammer_prefix_array(index),
      Value: f.NewArrowFunction(
        nil,
        nil,
        f.NewNodeList([]*shimast.Node{
          nativefactories.IdentifierFactory.Parameter("_schema", nativefactories.TypeFactory.Keyword("any", props.Context.Emit), nil, props.Context.Emit),
          nativefactories.IdentifierFactory.Parameter("_recursive", nativefactories.TypeFactory.Keyword("boolean", props.Context.Emit), f.NewKeywordExpression(shimast.KindTrueKeyword), props.Context.Emit),
          nativefactories.IdentifierFactory.Parameter("_depth", nativefactories.TypeFactory.Keyword("number", props.Context.Emit), nativefactories.ExpressionFactory.Number(0, props.Context.Emit), props.Context.Emit),
        }),
        nativefactories.TypeFactory.Keyword("any", props.Context.Emit),
        nil,
        f.NewToken(shimast.KindEqualsGreaterThanToken),
        nativehelpers.RandomJoiner.Array(nativehelpers.RandomJoiner_ArrayProps{
          Decode: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
            return randomProgrammer_decode(randomProgrammer_decodeProps{
              Context: props.Context,
              Functor: props.Functor,
              Explore: randomProgrammer_IExplore{
                Recursive: true,
                Function:  true,
              },
              Metadata: metadata,
            })
          },
          Recursive:  true,
          Expression: randomProgrammer_coalesce(props.Context, "array", "randomArray"),
          Array:      array,
          Schema:     nil,
          Emit:       props.Context.Emit,
        }),
      ),
    }, props.Context.Emit))
  }
  return output
}

func randomProgrammer_write_tuple_functions(props struct {
  Context    nativecontext.ITypiaContext
  Functor    *nativehelpers.FunctionProgrammer
  Collection *schemametadata.MetadataCollection
}) []*shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  output := []*shimast.Node{}
  objectRanks, tupleRanks := nativehelpers.RandomJoiner.TerminationRanks(props.Collection.Objects(), props.Collection.Tuples())
  for _, tuple := range props.Collection.Tuples() {
    if tuple.Recursive == false {
      continue
    }
    index := 0
    if tuple.Index != nil {
      index = *tuple.Index
    }
    tuple := tuple
    if tupleRanks[tuple] == 0 {
      panic(nativecontext.NewTransformerError(nativecontext.TransformerError_IProps{
        Code:    props.Functor.Method,
        Message: fmt.Sprintf("recursive type %q cannot be randomly generated because the recursion never terminates; give it a nullable, optional, or array/set/map escape.", tuple.Name),
      }))
    }
    output = append(output, nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{
      Name: randomProgrammer_prefix_tuple(index),
      Value: f.NewArrowFunction(
        nil,
        nil,
        f.NewNodeList([]*shimast.Node{
          nativefactories.IdentifierFactory.Parameter("_recursive", nativefactories.TypeFactory.Keyword("boolean", props.Context.Emit), f.NewKeywordExpression(shimast.KindTrueKeyword), props.Context.Emit),
          nativefactories.IdentifierFactory.Parameter("_depth", nativefactories.TypeFactory.Keyword("number", props.Context.Emit), nativefactories.ExpressionFactory.Number(0, props.Context.Emit), props.Context.Emit),
        }),
        nativefactories.TypeFactory.Keyword("any", props.Context.Emit),
        nil,
        f.NewToken(shimast.KindEqualsGreaterThanToken),
        nativehelpers.RandomJoiner.Tuple(nativehelpers.RandomJoiner_TupleProps{
          Decode: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
            return randomProgrammer_decode(randomProgrammer_decodeProps{
              Context: props.Context,
              Functor: props.Functor,
              Explore: randomProgrammer_IExplore{
                Function:    true,
                Recursive:   true,
                Tuple:       tuple,
                ObjectRanks: objectRanks,
                TupleRanks:  tupleRanks,
              },
              Metadata: metadata,
            })
          },
          Elements:        tuple.Elements,
          ArrayExpression: randomProgrammer_coalesce(props.Context, "array", "randomArray"),
          HasDepth:        true,
          Emit:            props.Context.Emit,
        }),
      ),
    }, props.Context.Emit))
  }
  return output
}

func randomProgrammer_decode(props randomProgrammer_decodeProps) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  expressions := []*shimast.Node{}
  if props.Metadata.Any {
    expressions = append(expressions, f.NewStringLiteral("any type used...", shimast.TokenFlagsNone))
  }
  if props.Metadata.IsRequired() == false || len(props.Metadata.Functions) != 0 {
    expressions = append(expressions, f.NewIdentifier("undefined"))
  }
  if props.Metadata.Nullable {
    expressions = append(expressions, f.NewKeywordExpression(shimast.KindNullKeyword))
  }
  for _, constant := range props.Metadata.Constants {
    for _, value := range constant.Values {
      if constant.Type == "boolean" {
        if truthy, _ := value.Value.(bool); truthy {
          expressions = append(expressions, f.NewKeywordExpression(shimast.KindTrueKeyword))
        } else {
          expressions = append(expressions, f.NewKeywordExpression(shimast.KindFalseKeyword))
        }
      } else if constant.Type == "bigint" {
        expressions = append(expressions, nativefactories.ExpressionFactory.Bigint(value.Value, props.Context.Emit))
      } else if constant.Type == "number" {
        expressions = append(expressions, nativefactories.ExpressionFactory.Number(value.Value, props.Context.Emit))
      } else {
        expressions = append(expressions, f.NewStringLiteral(fmt.Sprint(value.Value), shimast.TokenFlagsNone))
      }
    }
  }
  for _, template := range props.Metadata.Templates {
    expressions = append(expressions, randomProgrammer_decode_template(struct {
      Context  nativecontext.ITypiaContext
      Functor  *nativehelpers.FunctionProgrammer
      Explore  randomProgrammer_IExplore
      Template *schemametadata.MetadataTemplate
    }{
      Context: props.Context, Functor: props.Functor, Explore: props.Explore, Template: template,
    }))
  }
  for _, atomic := range props.Metadata.Atomics {
    expressions = append(expressions, randomProgrammer_decode_atomic(randomProgrammer_decodeAtomicProps{
      Context: props.Context,
      Atomic:  atomic,
    })...)
  }
  if props.Metadata.Escaped != nil {
    next := props
    next.Metadata = props.Metadata.Escaped.Returns
    expressions = append(expressions, randomProgrammer_decode(next))
  }
  for _, array := range props.Metadata.Arrays {
    next := props
    expressions = append(expressions, randomProgrammer_decode_array(randomProgrammer_decodeArrayProps{
      Context: next.Context,
      Functor: next.Functor,
      Explore: next.Explore,
      Array:   array,
    })...)
  }
  for _, tuple := range props.Metadata.Tuples {
    expressions = append(expressions, randomProgrammer_decode_tuple(randomProgrammer_decodeTupleProps{
      Context: props.Context,
      Functor: props.Functor,
      Explore: props.Explore,
      Tuple:   tuple,
    }))
  }
  for _, object := range props.Metadata.Objects {
    expressions = append(expressions, randomProgrammer_decode_object(randomProgrammer_decodeObjectProps{
      Functor: props.Functor,
      Explore: props.Explore,
      Object:  object.Type,
      Emit:    props.Context.Emit,
    }))
  }
  for _, native := range props.Metadata.Natives {
    expressions = append(expressions, randomProgrammer_decode_native(struct {
      Context nativecontext.ITypiaContext
      Functor *nativehelpers.FunctionProgrammer
      Explore randomProgrammer_IExplore
      Name    string
    }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: native.Name}))
  }
  for _, set := range props.Metadata.Sets {
    expressions = append(expressions, randomProgrammer_decode_set(struct {
      Context nativecontext.ITypiaContext
      Functor *nativehelpers.FunctionProgrammer
      Explore randomProgrammer_IExplore
      Set     *schemametadata.MetadataSet
    }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Set: set}))
  }
  for _, entry := range props.Metadata.Maps {
    expressions = append(expressions, randomProgrammer_decode_map(struct {
      Context nativecontext.ITypiaContext
      Functor *nativehelpers.FunctionProgrammer
      Explore randomProgrammer_IExplore
      Map     *schemametadata.MetadataMap
    }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Map: entry}))
  }
  if len(expressions) == 1 {
    return expressions[0]
  }
  if escape := randomProgrammer_recursion_escape(props); escape != nil {
    return nativefactories.ExpressionFactory.Conditional(
      f.NewBinaryExpression(
        nil,
        nativefactories.ExpressionFactory.Number(nativehelpers.RandomJoiner_RECURSION_CUTOFF, props.Context.Emit),
        nil,
        f.NewToken(shimast.KindGreaterThanEqualsToken),
        f.NewIdentifier("_depth"),
      ),
      randomProgrammer_decode_pick(props, expressions),
      escape,
      props.Context.Emit,
    )
  }
  return randomProgrammer_decode_pick(props, expressions)
}

// randomProgrammer_decode_pick selects a lazy candidate through the optional pick hook or uniform built-in fallback.
// The custom hook receives its generator object as the receiver; only the selected candidate executes.
func randomProgrammer_decode_pick(props randomProgrammer_decodeProps, expressions []*shimast.Node) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  pickers := make([]*shimast.Node, 0, len(expressions))
  for _, expr := range expressions {
    value := expr
    pickers = append(pickers, f.NewArrowFunction(
      nil,
      nil,
      f.NewNodeList(nil),
      nil,
      nil,
      f.NewToken(shimast.KindEqualsGreaterThanToken),
      value,
    ))
  }
  return f.NewCallExpression(
    f.NewCallExpression(
      nativefactories.IdentifierFactory.Access(props.Context.Emit, randomProgrammer_coalesce(props.Context, "pick", "randomPick"), "call"),
      nil,
      nil,
      f.NewNodeList([]*shimast.Node{
        f.NewIdentifier("_generator"),
        f.NewArrayLiteralExpression(f.NewNodeList(pickers), true),
      }),
      shimast.NodeFlagsNone,
    ),
    nil,
    nil,
    nil,
    shimast.NodeFlagsNone,
  )
}

// randomProgrammer_recursion_escape selects a terminating branch after the
// depth cutoff. Nullable and optional escapes retain priority. Otherwise only
// object and tuple alternatives from earlier finite-construction rounds remain,
// so an indirect required path back to the owner cannot masquerade as a leaf.
// Primitive and container alternatives retain their existing decoders and guards.
// Nonrecursive unions and all pre-cutoff choices keep the original lazy picker.
// Object helpers inherit depth even when their own metadata is not recursive.
func randomProgrammer_recursion_escape(props randomProgrammer_decodeProps) *shimast.Node {
  if props.Explore.Function == false {
    return nil
  }
  if !randomProgrammer_has_recursive_alternative(props.Metadata) {
    return nil
  }
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  if props.Metadata.Nullable {
    return f.NewKeywordExpression(shimast.KindNullKeyword)
  }
  if props.Metadata.IsRequired() == false {
    return f.NewIdentifier("undefined")
  }
  rank := props.Explore.ObjectRanks[props.Explore.Object]
  if props.Explore.Tuple != nil {
    rank = props.Explore.TupleRanks[props.Explore.Tuple]
  }
  if rank == 0 {
    return nil
  }
  finite := props.Metadata.ShallowClone()
  finite.Objects = nil
  finite.Tuples = nil
  for _, object := range props.Metadata.Objects {
    if r := props.Explore.ObjectRanks[object.Type]; r > 0 && r < rank {
      finite.Objects = append(finite.Objects, object)
    }
  }
  for _, tuple := range props.Metadata.Tuples {
    if r := props.Explore.TupleRanks[tuple.Type]; r > 0 && r < rank {
      finite.Tuples = append(finite.Tuples, tuple)
    }
  }
  if finite.Empty() || finite.Size() == props.Metadata.Size() {
    return nil
  }
  props.Metadata = finite
  return randomProgrammer_decode(props)
}

// randomProgrammer_has_recursive_alternative identifies the object and tuple
// choices whose nullable, optional or finite-union escape needs a depth guard.
// Containers keep their own guards rather than changing optional inclusion.
func randomProgrammer_has_recursive_alternative(metadata *schemametadata.MetadataSchema) bool {
  for _, object := range metadata.Objects {
    if nativehelpers.RandomJoiner.IsRecursiveObject(object.Type) {
      return true
    }
  }
  for _, tuple := range metadata.Tuples {
    if nativehelpers.RandomJoiner.IsRecursiveTuple(tuple.Type) {
      return true
    }
  }
  return false
}

func randomProgrammer_decode_atomic(props randomProgrammer_decodeAtomicProps) []*shimast.Node {
  var schemaList []nativeiterate.JsonSchema
  if props.Atomic.Type == "boolean" {
    schemaList = nativeiterate.Json_schema_boolean_export(props.Atomic)
  } else if props.Atomic.Type == "string" {
    schemaList = nativeiterate.Json_schema_string_export(props.Atomic)
  } else if props.Atomic.Type == "bigint" {
    schemaList = nativeiterate.Json_schema_bigint_export(props.Atomic)
  } else {
    schemaList = nativeiterate.Json_schema_number_export(props.Atomic)
  }
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  output := make([]*shimast.Node, 0, len(schemaList))
  for _, schema := range schemaList {
    composed := randomProgrammer_compose_atomic(props.Atomic.Type, schema, props.Context.Emit)
    output = append(output, f.NewCallExpression(
      nativefactories.ExpressionFactory.Coalesce(
        nativefactories.IdentifierFactory.Access(props.Context.Emit, f.NewIdentifier("_generator"), composed.Method, true),
        randomProgrammer_internal(props.Context, composed.Internal),
        props.Context.Emit,
      ),
      nil,
      nil,
      f.NewNodeList(composed.Arguments),
      shimast.NodeFlagsNone,
    ))
  }
  return output
}

type randomProgrammer_composedAtomic struct {
  Method    string
  Internal  string
  Arguments []*shimast.Node
}

func randomProgrammer_compose_atomic(atomicType string, schema nativeiterate.JsonSchema, emit *shimprinter.EmitContext) randomProgrammer_composedAtomic {
  f := nativecontext.NodeFactoryOf(emit)
  if atomicType == "string" {
    // A string leaf that also carries a length tag needs the bounds forwarded
    // to the format and pattern generators; only the plain-string fall-through
    // used to receive the full schema, so a format or pattern combined with
    // minLength/maxLength was generated at the wrong length and failed its own
    // validator (issue #2189).
    lengthArgs := randomProgrammer_length_argument(schema, emit)
    if raw, ok := schema["format"].(string); ok && raw != "" {
      if raw == "date-time" {
        return randomProgrammer_composedAtomic{Method: "datetime", Internal: "randomFormatDatetime", Arguments: lengthArgs}
      }
      method := randomProgrammer_format_method(raw)
      return randomProgrammer_composedAtomic{
        Method:    method,
        Internal:  "randomFormat" + randomProgrammer_format_pascal(raw),
        Arguments: lengthArgs,
      }
    }
    if pattern, ok := schema["pattern"].(string); ok && pattern != "" {
      arguments := []*shimast.Node{
        f.NewNewExpression(
          f.NewIdentifier("RegExp"),
          nil,
          f.NewNodeList([]*shimast.Node{f.NewStringLiteral(pattern, shimast.TokenFlagsNone)}),
        ),
      }
      arguments = append(arguments, lengthArgs...)
      return randomProgrammer_composedAtomic{
        Method:    "pattern",
        Internal:  "randomPattern",
        Arguments: arguments,
      }
    }
  } else if atomicType == "number" {
    if typ, ok := schema["type"].(string); ok && typ == "integer" {
      return randomProgrammer_composedAtomic{
        Method:    "integer",
        Internal:  "randomInteger",
        Arguments: []*shimast.Node{nativefactories.LiteralFactory.Write(schema, emit)},
      }
    }
  } else if atomicType == "boolean" {
    return randomProgrammer_composedAtomic{
      Method:   "boolean",
      Internal: "randomBoolean",
    }
  }
  return randomProgrammer_composedAtomic{
    Method:    atomicType,
    Internal:  "random" + randomProgrammer_capitalize(atomicType),
    Arguments: []*shimast.Node{nativefactories.LiteralFactory.Write(schema, emit)},
  }
}

// randomProgrammer_length_argument forwards the minLength/maxLength bounds of a
// string leaf to the format and pattern generators as a
// `{ minLength?, maxLength? }` object literal, or nil when the leaf carries no
// length tag so the format-only and pattern-only emission stays byte-identical.
func randomProgrammer_length_argument(schema nativeiterate.JsonSchema, emit *shimprinter.EmitContext) []*shimast.Node {
  length := map[string]any{}
  if value, ok := schema["minLength"]; ok {
    length["minLength"] = value
  }
  if value, ok := schema["maxLength"]; ok {
    length["maxLength"] = value
  }
  if len(length) == 0 {
    return nil
  }
  return []*shimast.Node{nativefactories.LiteralFactory.Write(length, emit)}
}

func randomProgrammer_decode_template(props struct {
  Context  nativecontext.ITypiaContext
  Functor  *nativehelpers.FunctionProgrammer
  Explore  randomProgrammer_IExplore
  Template *schemametadata.MetadataTemplate
}) *shimast.Node {
  expressions := make([]*shimast.Expression, 0, len(props.Template.Row))
  for _, metadata := range props.Template.Row {
    expressions = append(expressions, randomProgrammer_decode(randomProgrammer_decodeProps{
      Context:  props.Context,
      Functor:  props.Functor,
      Explore:  props.Explore,
      Metadata: metadata,
    }))
  }
  return nativefactories.TemplateFactory.Generate(expressions, props.Context.Emit)
}

func randomProgrammer_decode_array(props randomProgrammer_decodeArrayProps) []*shimast.Node {
  components := &nativeiterate.OpenApi_IComponents{}
  schemaList := nativeiterate.Json_schema_array_export(nativeiterate.Json_schema_array_export_props{
    Components: components,
    Array:      props.Array,
  })
  schemaList = randomProgrammer_array_schema_list(components, schemaList)
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  output := make([]*shimast.Node, 0, len(schemaList))
  if props.Array.Type.Recursive {
    if tag := randomProgrammer_find_positive_min_items(props.Array.Tags); tag != nil {
      panic(nativecontext.NewTransformerError(nativecontext.TransformerError_IProps{
        Code:    props.Functor.Method,
        Message: fmt.Sprintf("recursive array type cannot have %s.", tag.Name),
      }))
    }
    for _, schema := range schemaList {
      arguments := []*shimast.Node{
        randomProgrammer_schema_without_items(schema, props.Context.Emit),
      }
      if props.Explore.Function {
        recursive := f.NewIdentifier("_recursive")
        if props.Explore.Recursive {
          recursive = f.NewKeywordExpression(shimast.KindTrueKeyword)
        }
        depth := f.NewIdentifier("_depth")
        if props.Explore.Recursive {
          depth = f.NewBinaryExpression(
            nil,
            nativefactories.ExpressionFactory.Number(1, props.Context.Emit),
            nil,
            f.NewToken(shimast.KindPlusToken),
            f.NewIdentifier("_depth"),
          )
        }
        arguments = append(arguments, recursive, depth)
      }
      output = append(output, f.NewCallExpression(
        f.NewIdentifier(props.Functor.UseLocal(randomProgrammer_prefix_array(*props.Array.Type.Index))),
        nil,
        nil,
        f.NewNodeList(arguments),
        shimast.NodeFlagsNone,
      ))
    }
    return output
  }
  for _, schema := range schemaList {
    schema := schema
    guardProps := nativehelpers.RandomJoiner_RecursiveArrayGuardProps{
      Array:  props.Array.Type,
      Object: props.Explore.Object,
      Tuple:  props.Explore.Tuple,
    }
    requiredGuard := nativehelpers.RandomJoiner.RequiresRecursiveArrayGuardFor(guardProps)
    directOwnerPath := nativehelpers.RandomJoiner.HasDirectRecursiveOwnerPathFor(guardProps)
    positiveMinItems := randomProgrammer_find_positive_min_items(props.Array.Tags)
    if props.Explore.Recursive && positiveMinItems != nil && (requiredGuard || directOwnerPath) {
      panic(nativecontext.NewTransformerError(nativecontext.TransformerError_IProps{
        Code:    props.Functor.Method,
        Message: fmt.Sprintf("recursive array type cannot have %s.", positiveMinItems.Name),
      }))
    }
    ownerPath := requiredGuard || nativehelpers.RandomJoiner.HasRecursiveOwnerPathFor(guardProps)
    guardRecursive := props.Explore.Recursive &&
      ownerPath &&
      !(positiveMinItems != nil && requiredGuard == false)
    output = append(output, nativehelpers.RandomJoiner.Array(nativehelpers.RandomJoiner_ArrayProps{
      Decode: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
        return randomProgrammer_decode(randomProgrammer_decodeProps{
          Context:  props.Context,
          Functor:  props.Functor,
          Explore:  props.Explore,
          Metadata: metadata,
        })
      },
      Expression: randomProgrammer_coalesce(props.Context, "array", "randomArray"),
      Array:      props.Array.Type,
      Recursive:  guardRecursive,
      Schema:     schema,
      Emit:       props.Context.Emit,
    }))
  }
  return output
}

func randomProgrammer_decode_tuple(props randomProgrammer_decodeTupleProps) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  if props.Tuple.Type.Recursive {
    depth := nativefactories.ExpressionFactory.Number(0, props.Context.Emit)
    if props.Explore.Function {
      depth = f.NewBinaryExpression(
        nil,
        nativefactories.ExpressionFactory.Number(1, props.Context.Emit),
        nil,
        f.NewToken(shimast.KindPlusToken),
        f.NewIdentifier("_depth"),
      )
      if props.Explore.Recursive == false {
        depth = nativefactories.ExpressionFactory.Conditional(
          f.NewIdentifier("_recursive"),
          depth,
          nativefactories.ExpressionFactory.Number(0, props.Context.Emit),
          props.Context.Emit,
        )
      }
    }
    return f.NewCallExpression(
      f.NewIdentifier(props.Functor.UseLocal(randomProgrammer_prefix_tuple(*props.Tuple.Type.Index))),
      nil,
      nil,
      f.NewNodeList([]*shimast.Node{
        f.NewKeywordExpression(shimast.KindTrueKeyword),
        depth,
      }),
      shimast.NodeFlagsNone,
    )
  }
  return nativehelpers.RandomJoiner.Tuple(nativehelpers.RandomJoiner_TupleProps{
    Decode: func(metadata *schemametadata.MetadataSchema) *shimast.Node {
      return randomProgrammer_decode(randomProgrammer_decodeProps{
        Context:  props.Context,
        Functor:  props.Functor,
        Explore:  props.Explore,
        Metadata: metadata,
      })
    },
    Elements:        props.Tuple.Type.Elements,
    ArrayExpression: randomProgrammer_coalesce(props.Context, "array", "randomArray"),
    HasDepth:        props.Explore.Function,
    Emit:            props.Context.Emit,
  })
}

func randomProgrammer_decode_object(props randomProgrammer_decodeObjectProps) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Emit)
  var args *shimast.NodeList
  if props.Explore.Function {
    recursive := f.NewIdentifier("_recursive")
    if props.Explore.Recursive {
      recursive = f.NewKeywordExpression(shimast.KindTrueKeyword)
    }
    args = f.NewNodeList([]*shimast.Node{
      recursive,
      nativefactories.ExpressionFactory.Conditional(
        f.NewIdentifier("_recursive"),
        f.NewBinaryExpression(
          nil,
          nativefactories.ExpressionFactory.Number(1, props.Emit),
          nil,
          f.NewToken(shimast.KindPlusToken),
          f.NewIdentifier("_depth"),
        ),
        f.NewIdentifier("_depth"),
        props.Emit,
      ),
    })
  }
  return f.NewCallExpression(
    f.NewIdentifier(props.Functor.UseLocal(randomProgrammer_prefix_object(props.Object.Index))),
    nil,
    nil,
    args,
    shimast.NodeFlagsNone,
  )
}

func randomProgrammer_decode_set(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Set     *schemametadata.MetadataSet
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  array := schemametadata.MetadataArray_create(schemametadata.MetadataArray{
    Tags: [][]schemametadata.IMetadataTypeTag{},
    Type: schemametadata.MetadataArrayType_create(schemametadata.MetadataArrayType{
      Value:     props.Set.Value,
      Recursive: false,
      Index:     nil,
      Nullables: []bool{},
      Name:      props.Set.GetName(),
    }),
  })
  return f.NewNewExpression(
    f.NewIdentifier("Set"),
    nil,
    f.NewNodeList([]*shimast.Node{
      randomProgrammer_first(randomProgrammer_decode_array(randomProgrammer_decodeArrayProps{
        Context: props.Context,
        Functor: props.Functor,
        Explore: props.Explore,
        Array:   array,
      }), props.Context.Emit),
    }),
  )
}

func randomProgrammer_decode_map(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Map     *schemametadata.MetadataMap
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  ofMap := true
  tupleType := schemametadata.MetadataTupleType_create(schemametadata.MetadataTupleType{
    Name:      fmt.Sprintf("[%s, %s]", props.Map.Key.GetName(), props.Map.Value.GetName()),
    Index:     nil,
    Recursive: false,
    Nullables: []bool{},
    Elements:  []*schemametadata.MetadataSchema{props.Map.Key, props.Map.Value},
    Of_map:    &ofMap,
  })
  value := schemametadata.MetadataSchema_initialize()
  value.Tuples = []*schemametadata.MetadataTuple{
    schemametadata.MetadataTuple_create(schemametadata.MetadataTuple{
      Type: tupleType,
      Tags: [][]schemametadata.IMetadataTypeTag{},
    }),
  }
  array := schemametadata.MetadataArray_create(schemametadata.MetadataArray{
    Tags: [][]schemametadata.IMetadataTypeTag{},
    Type: schemametadata.MetadataArrayType_create(schemametadata.MetadataArrayType{
      Name:      props.Map.GetName(),
      Index:     nil,
      Recursive: false,
      Nullables: []bool{},
      Value:     value,
    }),
  })
  return f.NewNewExpression(
    f.NewIdentifier("Map"),
    nil,
    f.NewNodeList([]*shimast.Node{
      randomProgrammer_first(randomProgrammer_decode_array(randomProgrammer_decodeArrayProps{
        Context: props.Context,
        Functor: props.Functor,
        Explore: props.Explore,
        Array:   array,
      }), props.Context.Emit),
    }),
  )
}

func randomProgrammer_decode_native(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  if atomic, ok := schemametadata.MetadataSchema_atomicLikeNative(props.Name); ok {
    return randomProgrammer_first(randomProgrammer_decode_atomic(randomProgrammer_decodeAtomicProps{
      Context: props.Context,
      Atomic: schemametadata.MetadataAtomic_create(schemametadata.MetadataAtomic{
        Type: atomic,
        Tags: [][]schemametadata.IMetadataTypeTag{},
      }),
    }), props.Context.Emit)
  }
  if props.Name == "Date" {
    return randomProgrammer_decode_native_date(props.Context)
  }
  if randomProgrammer_is_typed_array(props.Name) {
    return randomProgrammer_decode_native_byte_array(struct {
      Context nativecontext.ITypiaContext
      Functor *nativehelpers.FunctionProgrammer
      Explore randomProgrammer_IExplore
      Name    string
    }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: props.Name})
  }
  if props.Name == "ArrayBuffer" || props.Name == "SharedArrayBuffer" {
    return randomProgrammer_decode_native_array_buffer(struct {
      Context nativecontext.ITypiaContext
      Functor *nativehelpers.FunctionProgrammer
      Explore randomProgrammer_IExplore
      Name    string
    }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: props.Name})
  }
  if props.Name == "DataView" {
    return randomProgrammer_decode_native_data_view(props)
  }
  if props.Name == "Blob" {
    return randomProgrammer_decode_native_blob(props)
  }
  if props.Name == "File" {
    return randomProgrammer_decode_native_file(props)
  }
  if props.Name == "RegExp" {
    return randomProgrammer_decode_regexp(props.Context)
  }
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  return f.NewNewExpression(f.NewIdentifier(props.Name), nil, f.NewNodeList(nil))
}

func randomProgrammer_decode_native_date(context nativecontext.ITypiaContext) *shimast.Node {
  f := nativecontext.NodeFactoryOf(context.Emit)
  return f.NewNewExpression(
    f.NewIdentifier("Date"),
    nil,
    f.NewNodeList([]*shimast.Node{
      f.NewCallExpression(randomProgrammer_coalesce(context, "datetime", "randomFormatDatetime"), nil, nil, f.NewNodeList(nil), shimast.NodeFlagsNone),
    }),
  )
}

func randomProgrammer_decode_native_byte_array(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  protobufType, minimum, maximum := randomProgrammer_typed_array_range(props.Name)
  atomic := "number"
  if props.Name == "BigInt64Array" || props.Name == "BigUint64Array" {
    atomic = "bigint"
  }
  value := schemametadata.MetadataSchema_initialize()
  value.Atomics = []*schemametadata.MetadataAtomic{
    schemametadata.MetadataAtomic_create(schemametadata.MetadataAtomic{
      Type: atomic,
      Tags: [][]schemametadata.IMetadataTypeTag{randomProgrammer_tags([]schemametadata.IMetadataTypeTag{},
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "type", Type: atomic, Value: protobufType}),
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "minimum", Type: "number", Value: minimum}),
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "maximum", Type: "number", Value: maximum}),
      )},
    }),
  }
  array := schemametadata.MetadataArray_create(schemametadata.MetadataArray{
    Tags: [][]schemametadata.IMetadataTypeTag{},
    Type: schemametadata.MetadataArrayType_create(schemametadata.MetadataArrayType{
      Name:      fmt.Sprintf("%s<%s>", props.Name, atomic),
      Value:     value,
      Recursive: false,
      Index:     nil,
      Nullables: []bool{},
    }),
  })
  return f.NewNewExpression(
    f.NewIdentifier(props.Name),
    nil,
    f.NewNodeList(randomProgrammer_decode_array(randomProgrammer_decodeArrayProps{
      Context: props.Context,
      Functor: props.Functor,
      Explore: props.Explore,
      Array:   array,
    })),
  )
}

func randomProgrammer_decode_native_blob(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  return f.NewNewExpression(
    f.NewIdentifier("Blob"),
    nil,
    f.NewNodeList([]*shimast.Node{
      f.NewArrayLiteralExpression(f.NewNodeList([]*shimast.Node{
        randomProgrammer_decode_native_byte_array(struct {
          Context nativecontext.ITypiaContext
          Functor *nativehelpers.FunctionProgrammer
          Explore randomProgrammer_IExplore
          Name    string
        }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: "Uint8Array"}),
      }), true),
    }),
  )
}

func randomProgrammer_decode_native_file(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  return f.NewNewExpression(
    f.NewIdentifier("File"),
    nil,
    f.NewNodeList([]*shimast.Node{
      f.NewArrayLiteralExpression(f.NewNodeList([]*shimast.Node{
        randomProgrammer_decode_native_byte_array(struct {
          Context nativecontext.ITypiaContext
          Functor *nativehelpers.FunctionProgrammer
          Explore randomProgrammer_IExplore
          Name    string
        }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: "Uint8Array"}),
      }), true),
      f.NewTemplateExpression(
        f.NewTemplateHead("", "", shimast.TokenFlagsNone),
        f.NewNodeList([]*shimast.Node{
          f.NewTemplateSpan(
            randomProgrammer_write_ranged_string(props.Context, 1, 8),
            f.NewTemplateMiddle(".", ".", shimast.TokenFlagsNone),
          ),
          f.NewTemplateSpan(
            randomProgrammer_write_ranged_string(props.Context, 3, 3),
            f.NewTemplateTail("", "", shimast.TokenFlagsNone),
          ),
        }),
      ),
    }),
  )
}

func randomProgrammer_decode_native_array_buffer(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  if props.Name == "ArrayBuffer" {
    return nativefactories.IdentifierFactory.Access(
      props.Context.Emit,
      randomProgrammer_decode_native_byte_array(struct {
        Context nativecontext.ITypiaContext
        Functor *nativehelpers.FunctionProgrammer
        Explore randomProgrammer_IExplore
        Name    string
      }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: "Uint8Array"}),
      "buffer",
    )
  }
  length := randomProgrammer_first(randomProgrammer_decode_atomic(randomProgrammer_decodeAtomicProps{
    Context: props.Context,
    Atomic: schemametadata.MetadataAtomic_create(schemametadata.MetadataAtomic{
      Type: "number",
      Tags: [][]schemametadata.IMetadataTypeTag{nativefactories.MetadataCommentTagFactory.Get(struct {
        Kind  string
        Type  string
        Value string
      }{Kind: "type", Type: "number", Value: "uint32"})},
    }),
  }), props.Context.Emit)
  byteValue := randomProgrammer_first(randomProgrammer_decode_atomic(randomProgrammer_decodeAtomicProps{
    Context: props.Context,
    Atomic: schemametadata.MetadataAtomic_create(schemametadata.MetadataAtomic{
      Type: "number",
      Tags: [][]schemametadata.IMetadataTypeTag{randomProgrammer_tags([]schemametadata.IMetadataTypeTag{},
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "type", Type: "number", Value: "uint32"}),
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "minimum", Type: "number", Value: "0"}),
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "maximum", Type: "number", Value: "255"}),
      )},
    }),
  }), props.Context.Emit)
  return nativefactories.ExpressionFactory.SelfCall(props.Context.Emit, f.NewBlock(f.NewNodeList([]*shimast.Node{
    nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{Name: "length", Value: length}, props.Context.Emit),
    nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{
      Name: "buffer",
      Value: f.NewNewExpression(
        f.NewIdentifier("SharedArrayBuffer"),
        nil,
        f.NewNodeList([]*shimast.Node{f.NewIdentifier("length")}),
      ),
    }, props.Context.Emit),
    nativefactories.StatementFactory.Constant(nativefactories.StatementFactory_ConstantProps{
      Name: "bytes",
      Value: f.NewNewExpression(
        f.NewIdentifier("Uint8Array"),
        nil,
        f.NewNodeList([]*shimast.Node{f.NewIdentifier("buffer")}),
      ),
    }, props.Context.Emit),
    f.NewExpressionStatement(f.NewCallExpression(
      nativefactories.IdentifierFactory.Access(props.Context.Emit, f.NewIdentifier("bytes"), "set"),
      nil,
      nil,
      f.NewNodeList([]*shimast.Node{
        f.NewCallExpression(
          nativefactories.IdentifierFactory.Access(
            props.Context.Emit,
            f.NewCallExpression(
              nativefactories.IdentifierFactory.Access(
                props.Context.Emit,
                f.NewNewExpression(
                  f.NewIdentifier("Array"),
                  nil,
                  f.NewNodeList([]*shimast.Node{f.NewIdentifier("length")}),
                ),
                "fill",
              ),
              nil,
              nil,
              f.NewNodeList([]*shimast.Node{nativefactories.ExpressionFactory.Number(0, props.Context.Emit)}),
              shimast.NodeFlagsNone,
            ),
            "map",
          ),
          nil,
          nil,
          f.NewNodeList([]*shimast.Node{
            f.NewArrowFunction(nil, nil, f.NewNodeList(nil), nil, nil, f.NewToken(shimast.KindEqualsGreaterThanToken), byteValue),
          }),
          shimast.NodeFlagsNone,
        ),
        nativefactories.ExpressionFactory.Number(0, props.Context.Emit),
      }),
      shimast.NodeFlagsNone,
    )),
    f.NewReturnStatement(f.NewIdentifier("buffer")),
  }), true))
}

func randomProgrammer_decode_native_data_view(props struct {
  Context nativecontext.ITypiaContext
  Functor *nativehelpers.FunctionProgrammer
  Explore randomProgrammer_IExplore
  Name    string
}) *shimast.Node {
  f := nativecontext.NodeFactoryOf(props.Context.Emit)
  return f.NewNewExpression(
    f.NewIdentifier("DataView"),
    nil,
    f.NewNodeList([]*shimast.Node{
      nativefactories.IdentifierFactory.Access(
        props.Context.Emit,
        randomProgrammer_decode_native_byte_array(struct {
          Context nativecontext.ITypiaContext
          Functor *nativehelpers.FunctionProgrammer
          Explore randomProgrammer_IExplore
          Name    string
        }{Context: props.Context, Functor: props.Functor, Explore: props.Explore, Name: "Uint8Array"}),
        "buffer",
      ),
    }),
  )
}

func randomProgrammer_decode_regexp(context nativecontext.ITypiaContext) *shimast.Node {
  f := nativecontext.NodeFactoryOf(context.Emit)
  return f.NewNewExpression(
    f.NewIdentifier("RegExp"),
    nil,
    f.NewNodeList([]*shimast.Node{
      f.NewCallExpression(randomProgrammer_coalesce(context, "regex", "randomFormatRegex"), nil, nil, nil, shimast.NodeFlagsNone),
    }),
  )
}

func randomProgrammer_write_ranged_string(context nativecontext.ITypiaContext, minLength int, maxLength int) *shimast.Node {
  return randomProgrammer_first(randomProgrammer_decode_atomic(randomProgrammer_decodeAtomicProps{
    Context: context,
    Atomic: schemametadata.MetadataAtomic_create(schemametadata.MetadataAtomic{
      Type: "string",
      Tags: [][]schemametadata.IMetadataTypeTag{randomProgrammer_tags([]schemametadata.IMetadataTypeTag{},
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "minLength", Type: "string", Value: fmt.Sprint(minLength)}),
        nativefactories.MetadataCommentTagFactory.Get(struct {
          Kind  string
          Type  string
          Value string
        }{Kind: "maxLength", Type: "string", Value: fmt.Sprint(maxLength)}),
      )},
    }),
  }), context.Emit)
}

func randomProgrammer_coalesce(context nativecontext.ITypiaContext, method string, internal string) *shimast.Node {
  f := nativecontext.NodeFactoryOf(context.Emit)
  return nativefactories.ExpressionFactory.Coalesce(
    nativefactories.IdentifierFactory.Access(context.Emit, f.NewIdentifier("_generator"), method, true),
    randomProgrammer_internal(context, internal),
    context.Emit,
  )
}

func randomProgrammer_schema_without_items(schema nativeiterate.JsonSchema, emit *shimprinter.EmitContext) *shimast.Node {
  f := nativecontext.NodeFactoryOf(emit)
  keys := make([]string, 0, len(schema))
  for key := range schema {
    if key != "items" {
      keys = append(keys, key)
    }
  }
  sort.Strings(keys)
  properties := []*shimast.Node{}
  for _, key := range keys {
    properties = append(properties, f.NewPropertyAssignment(
      nil,
      nativefactories.IdentifierFactory.Identifier(key, emit),
      nil,
      nil,
      nativefactories.LiteralFactory.Write(schema[key], emit),
    ))
  }
  return f.NewObjectLiteralExpression(f.NewNodeList(properties), true)
}

func randomProgrammer_array_schema_list(
  components *nativeiterate.OpenApi_IComponents,
  schemaList []nativeiterate.JsonSchema,
) []nativeiterate.JsonSchema {
  if components == nil || components.Schemas == nil {
    return schemaList
  }
  output := make([]nativeiterate.JsonSchema, 0, len(schemaList))
  for _, schema := range schemaList {
    // The producer's reference identifies this use's component, which can
    // differ from the underlying array type when schema tags are present.
    ref, isReference := schema["$ref"].(string)
    key, isLocal := strings.CutPrefix(ref, "#/components/schemas/")
    target, exists := components.Schemas[key]
    if !isReference || !isLocal || !exists || len(target) == 0 {
      output = append(output, schema)
      continue
    }
    if oneOf, ok := target["oneOf"].([]nativeiterate.JsonSchema); ok {
      output = append(output, oneOf...)
    } else {
      output = append(output, target)
    }
  }
  return output
}

func randomProgrammer_internal(context nativecontext.ITypiaContext, name string) *shimast.Node {
  if importer := context.Importer; importer != nil {
    return importer.Internal(name)
  }
  return nativecontext.NodeFactoryOf(context.Emit).NewIdentifier(name)
}

func randomProgrammer_import_type(context nativecontext.ITypiaContext, props nativecontext.ImportProgrammer_TypeProps) *shimast.Node {
  if importer := context.Importer; importer != nil {
    return importer.Type(props)
  }
  f := nativecontext.NodeFactoryOf(context.Emit)
  if str, ok := props.Name.(string); ok {
    return f.NewTypeReferenceNode(f.NewIdentifier(str), f.NewNodeList(props.Arguments))
  }
  return props.Name.(*shimast.Node)
}

func randomProgrammer_type_reference(context nativecontext.ITypiaContext, typ *shimchecker.Type, name *string) *shimast.Node {
  f := nativecontext.NodeFactoryOf(context.Emit)
  if name != nil {
    return f.NewTypeReferenceNode(f.NewIdentifier(*name), nil)
  }
  return f.NewTypeReferenceNode(f.NewIdentifier(nativefactories.TypeFactory.GetFullName(nativefactories.TypeFactory_GetFullNameProps{
    Checker: context.Checker,
    Type:    typ,
  })), nil)
}

func randomProgrammer_method_text(modulo *shimast.Node) string {
  return nativehelpers.ModuloMethodText(modulo)
}

func randomProgrammer_errors(errors []nativefactories.MetadataFactory_IError) []nativecontext.TransformerError_MetadataFactory_IError {
  output := make([]nativecontext.TransformerError_MetadataFactory_IError, 0, len(errors))
  for _, err := range errors {
    output = append(output, nativecontext.TransformerError_MetadataFactory_IError{
      Name: err.Name,
      Explore: nativecontext.TransformerError_MetadataFactory_IExplore{
        Object:    err.Explore.Object,
        Property:  err.Explore.Property,
        Parameter: err.Explore.Parameter,
        Output:    err.Explore.Output,
      },
      Messages: append([]string{}, err.Messages...),
    })
  }
  return output
}

func randomProgrammer_prefix_object(i int) string {
  return fmt.Sprintf("%s%d", randomProgrammer_PREFIX_OBJECT, i)
}
func randomProgrammer_prefix_array(i int) string {
  return fmt.Sprintf("%s%d", randomProgrammer_PREFIX_ARRAY, i)
}
func randomProgrammer_prefix_tuple(i int) string {
  return fmt.Sprintf("%s%d", randomProgrammer_PREFIX_TUPLE, i)
}

func randomProgrammer_capitalize(str string) string {
  if str == "" {
    return ""
  }
  return strings.ToUpper(str[:1]) + str[1:]
}

func randomProgrammer_format_pascal(format string) string {
  parts := strings.Split(format, "-")
  for i, part := range parts {
    parts[i] = randomProgrammer_capitalize(part)
  }
  return strings.Join(parts, "")
}

func randomProgrammer_format_method(format string) string {
  parts := strings.Split(format, "-")
  for i, part := range parts {
    if i != 0 {
      parts[i] = randomProgrammer_capitalize(part)
    }
  }
  return strings.Join(parts, "")
}

func randomProgrammer_is_typed_array(name string) bool {
  switch name {
  case "Uint8Array", "Uint8ClampedArray", "Uint16Array", "Uint32Array", "BigUint64Array",
    "Int8Array", "Int16Array", "Int32Array", "BigInt64Array", "Float32Array", "Float64Array":
    return true
  default:
    return false
  }
}

// randomProgrammer_typed_array_range reports the type tag and range a TypedArray's
// elements are generated from.
//
// These strings become generation tags, not validation gates. BigInt typed
// arrays select a bigint atomic schema, while the minimum/maximum tags pass
// through the existing number-based schema representation. Endpoints beyond
// JavaScript's exact integer range therefore retain that representation's
// rounding limit. The default generator or a supplied generator consumes the
// resulting schema, and the TypedArray constructor performs its normal element
// conversion; this table does not promise an exact draw distribution.
func randomProgrammer_typed_array_range(name string) (string, string, string) {
  switch name {
  case "Uint8Array", "Uint8ClampedArray":
    return "uint32", "0", "255"
  case "Uint16Array":
    return "uint32", "0", "65535"
  case "Uint32Array":
    return "uint32", "0", "4294967295"
  case "BigUint64Array":
    return "uint64", "0", "18446744073709551615"
  case "Int8Array":
    return "int32", "-128", "127"
  case "Int16Array":
    return "int32", "-32768", "32767"
  case "Int32Array":
    return "int32", "-2147483648", "2147483647"
  case "BigInt64Array":
    return "int64", "-9223372036854775808", "9223372036854775807"
  case "Float32Array":
    return "float", "-3.4028235e38", "3.4028235e38"
  default:
    return "double", fmt.Sprint(math.SmallestNonzeroFloat64), fmt.Sprint(math.MaxFloat64)
  }
}

func randomProgrammer_tags(base []schemametadata.IMetadataTypeTag, rows ...[]schemametadata.IMetadataTypeTag) []schemametadata.IMetadataTypeTag {
  output := append([]schemametadata.IMetadataTypeTag{}, base...)
  for _, row := range rows {
    output = append(output, row...)
  }
  return output
}

func randomProgrammer_first(list []*shimast.Node, emit *shimprinter.EmitContext) *shimast.Node {
  if len(list) == 0 {
    return nativecontext.NodeFactoryOf(emit).NewIdentifier("undefined")
  }
  return list[0]
}
