package tagliatelle

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

type omitEmptyChecker struct {
	jsonMarshaler *types.Interface
	textMarshaler *types.Interface
}

func newOmitEmptyChecker() *omitEmptyChecker {
	return &omitEmptyChecker{
		jsonMarshaler: newMarshalerInterface("MarshalJSON"),
		textMarshaler: newMarshalerInterface("MarshalText"),
	}
}

func (c *omitEmptyChecker) check(pass *analysis.Pass, field *ast.Field) {
	if pass.TypesInfo == nil {
		return
	}

	_, flags, ok := lookupTagValue(field.Tag, "json")
	if !ok || !slices.Contains(flags, "omitempty") {
		return
	}

	typ := pass.TypesInfo.TypeOf(field.Type)
	if typ == nil {
		return
	}

	unaliased := types.Unalias(typ)

	_, isStruct := unaliased.Underlying().(*types.Struct)
	if !isStruct {
		return
	}

	if c.implementsMarshaler(unaliased) {
		return
	}

	pass.Reportf(field.Tag.Pos(), "json(omitempty): has no effect on non-pointer struct")
}

func (c *omitEmptyChecker) implementsMarshaler(typ types.Type) bool {
	if types.Implements(typ, c.jsonMarshaler) || types.Implements(typ, c.textMarshaler) {
		return true
	}

	ptr := types.NewPointer(typ)

	return types.Implements(ptr, c.jsonMarshaler) || types.Implements(ptr, c.textMarshaler)
}

func newMarshalerInterface(methodName string) *types.Interface {
	byteSlice := types.NewSlice(types.Typ[types.Byte])
	errType := types.Universe.Lookup("error").Type()

	results := types.NewTuple(
		types.NewParam(token.NoPos, nil, "", byteSlice),
		types.NewParam(token.NoPos, nil, "", errType),
	)

	sig := types.NewSignatureType(nil, nil, nil, nil, results, false)
	method := types.NewFunc(token.NoPos, nil, methodName, sig)

	return types.NewInterfaceType([]*types.Func{method}, nil).Complete()
}
