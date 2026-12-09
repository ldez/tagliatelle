package c

type Inner struct {
	Name string `json:"Name"`
}

type Sample struct {
	IgnoredPkgField Inner `json:"IgnoredPkgField,omitempty"`
}
