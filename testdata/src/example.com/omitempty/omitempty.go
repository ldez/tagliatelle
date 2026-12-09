package omitempty

import (
	"encoding"
	"encoding/json"
	"time"

	"example.com/fake/omitempty/sub"
)

type Plain struct {
	Value string `json:"value"`
}

type Empty struct{}

type PlainAlias = Plain

type PlainAlias2 = PlainAlias

type AnonStructAlias = struct {
	A int
}

type PlainPtr *Plain

type PlainPtrAlias = *Plain

type DerivedTime time.Time

type TimeAlias = time.Time

type ValueJSONMarshaler struct {
	Value string
}

func (ValueJSONMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`""`), nil
}

type DerivedJSONMarshaler ValueJSONMarshaler

type PtrJSONMarshaler struct {
	Value string
}

func (*PtrJSONMarshaler) MarshalJSON() ([]byte, error) {
	return []byte(`""`), nil
}

type ValueTextMarshaler struct {
	Value string
}

func (ValueTextMarshaler) MarshalText() ([]byte, error) {
	return []byte(""), nil
}

type PtrTextMarshaler struct {
	Value string
}

func (*PtrTextMarshaler) MarshalText() ([]byte, error) {
	return []byte(""), nil
}

type Uint8JSONMarshaler struct {
	Value string
}

func (Uint8JSONMarshaler) MarshalJSON() ([]uint8, error) {
	return []uint8(`""`), nil
}

type BadMarshaler struct {
	Value string
}

func (BadMarshaler) MarshalJSON() string {
	return `""`
}

type EmbeddedValueMarshaler struct {
	ValueJSONMarshaler
}

type EmbeddedPtrMarshaler struct {
	*PtrJSONMarshaler
}

type EmbeddedIfaceMarshaler struct {
	json.Marshaler
}

type EmbeddedTextIfaceMarshaler struct {
	encoding.TextMarshaler
}

type GenericPlain[T any] struct {
	Value T
}

type GenericPlainAlias[T any] = GenericPlain[T]

type GenericMarshaler[T any] struct {
	Value T
}

func (GenericMarshaler[T]) MarshalJSON() ([]byte, error) {
	return []byte(`""`), nil
}

type GenericHolder[T any] struct {
	Value T `json:"value,omitempty"`
}

type NonFunctionalCases struct {
	Direct        Plain                  `json:"direct,omitempty"`                // want `json\(omitempty\): has no effect on non-pointer struct`
	EmptyName     Plain                  `json:",omitempty"`                      // want `json\(omitempty\): has no effect on non-pointer struct`
	DashWithOpt   Plain                  `json:"-,omitempty"`                     // want `json\(omitempty\): has no effect on non-pointer struct`
	WithOmitZero  Plain                  `json:"withOmitZero,omitempty,omitzero"` // want `json\(omitempty\): has no effect on non-pointer struct`
	EmptyStruct   struct{}               `json:"emptyStruct,omitempty"`           // want `json\(omitempty\): has no effect on non-pointer struct`
	NamedEmpty    Empty                  `json:"namedEmpty,omitempty"`            // want `json\(omitempty\): has no effect on non-pointer struct`
	Alias         PlainAlias             `json:"alias,omitempty"`                 // want `json\(omitempty\): has no effect on non-pointer struct`
	ChainedAlias  PlainAlias2            `json:"chainedAlias,omitempty"`          // want `json\(omitempty\): has no effect on non-pointer struct`
	AnonAlias     AnonStructAlias        `json:"anonAlias,omitempty"`             // want `json\(omitempty\): has no effect on non-pointer struct`
	DerivedTime   DerivedTime            `json:"derivedTime,omitempty"`           // want `json\(omitempty\): has no effect on non-pointer struct`
	DerivedCustom DerivedJSONMarshaler   `json:"derivedCustom,omitempty"`         // want `json\(omitempty\): has no effect on non-pointer struct`
	BadMarshaler  BadMarshaler           `json:"badMarshaler,omitempty"`          // want `json\(omitempty\): has no effect on non-pointer struct`
	SubPlain      sub.Plain              `json:"subPlain,omitempty"`              // want `json\(omitempty\): has no effect on non-pointer struct`
	Generic       GenericPlain[int]      `json:"generic,omitempty"`               // want `json\(omitempty\): has no effect on non-pointer struct`
	GenericAlias  GenericPlainAlias[int] `json:"genericAlias,omitempty"`          // want `json\(omitempty\): has no effect on non-pointer struct`

	Inline struct {
		A string `json:"a"`
	} `json:"inline,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`

	NestedPtr *struct {
		Inner Plain `json:"inner,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
	} `json:"nestedPtr,omitempty"`
}

type EmbeddedNonFunctional struct {
	Plain `json:",omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
}

type EmbeddedNamedNonFunctional struct {
	Plain `json:"plain,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
}

type EmbeddedGenericNonFunctional struct {
	GenericPlain[int] `json:"generic,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
}

type ValidCases struct {
	NoOmitEmpty        Plain                      `json:"noOmitEmpty"`
	Skipped            Plain                      `json:"-"`
	NamedOmitEmpty     Plain                      `json:"omitempty"`
	OmitZeroOnly       Plain                      `json:"omitZeroOnly,omitzero"`
	YAMLOnly           Plain                      `yaml:"yamlOnly,omitempty"`
	InlineOption       Plain                      `json:",inline"`
	EmbedOption        Plain                      `json:",embed"`
	Pointer            *Plain                     `json:"pointer,omitempty"`
	PointerToAlias     *PlainAlias                `json:"pointerToAlias,omitempty"`
	NamedPointer       PlainPtr                   `json:"namedPointer,omitempty"`
	AliasPointer       PlainPtrAlias              `json:"aliasPointer,omitempty"`
	ValueJSON          ValueJSONMarshaler         `json:"valueJson,omitempty"`
	PtrJSON            PtrJSONMarshaler           `json:"ptrJson,omitempty"`
	ValueText          ValueTextMarshaler         `json:"valueText,omitempty"`
	PtrText            PtrTextMarshaler           `json:"ptrText,omitempty"`
	Uint8JSON          Uint8JSONMarshaler         `json:"uint8Json,omitempty"`
	StdTime            time.Time                  `json:"stdTime,omitempty"`
	AliasTime          TimeAlias                  `json:"aliasTime,omitempty"`
	EmbeddedVal        EmbeddedValueMarshaler     `json:"embeddedVal,omitempty"`
	EmbeddedPtr        EmbeddedPtrMarshaler       `json:"embeddedPtr,omitempty"`
	EmbeddedIface      EmbeddedIfaceMarshaler     `json:"embeddedIface,omitempty"`
	EmbeddedTextIface  EmbeddedTextIfaceMarshaler `json:"embeddedTextIface,omitempty"`
	GenericWithMarshal GenericMarshaler[int]      `json:"genericWithMarshal,omitempty"`
	SubCustomJSON      sub.CustomJSON             `json:"subCustomJson,omitempty"`
	SubCustomPtrText   sub.CustomPtrText          `json:"subCustomPtrText,omitempty"`
	Str                string                     `json:"str,omitempty"`
	Num                int                        `json:"num,omitempty"`
	Flag               bool                       `json:"flag,omitempty"`
	Float              float64                    `json:"float,omitempty"`
	Slice              []Plain                    `json:"slice,omitempty"`
	Array              [2]Plain                   `json:"array,omitempty"`
	Map                map[string]Plain           `json:"map,omitempty"`
	Any                any                        `json:"any,omitempty"`
	Duration           time.Duration              `json:"duration,omitempty"`
}

func localStructFunc() {
	type local struct {
		Bad  Plain  `json:"bad,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
		Good *Plain `json:"good,omitempty"`
	}

	_ = local{}
}
