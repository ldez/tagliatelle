package disabled

type Inner struct {
	Name string `json:"name"`
}

type Sample struct {
	StructWithOmitEmpty Inner `json:"structWithOmitEmpty,omitempty"`
	BadCase             Inner `json:"BadCase,omitempty"` // want `json\(camel\): got 'BadCase' want 'badCase'`
}
