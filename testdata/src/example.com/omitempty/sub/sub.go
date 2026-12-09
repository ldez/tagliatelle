package sub

type Plain struct {
	Value string
}

type CustomJSON struct {
	Value string
}

func (CustomJSON) MarshalJSON() ([]byte, error) {
	return []byte(`""`), nil
}

type CustomPtrText struct {
	Value string
}

func (*CustomPtrText) MarshalText() ([]byte, error) {
	return []byte(""), nil
}
