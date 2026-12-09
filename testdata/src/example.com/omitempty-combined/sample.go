package combined

type Inner struct {
	Name string `json:"name"`
}

type Sample struct {
	GoodCaseBadOmit Inner  `json:"goodCaseBadOmit,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
	BadCaseBadOmit  Inner  `json:"BadCaseBadOmit,omitempty"`  // want `json\(omitempty\): has no effect on non-pointer struct` `json\(camel\): got 'BadCaseBadOmit' want 'badCaseBadOmit'`
	GoodCasePtr     *Inner `json:"goodCasePtr,omitempty"`
	IgnoredField    Inner  `json:"IgnoredField,omitempty"`
}
