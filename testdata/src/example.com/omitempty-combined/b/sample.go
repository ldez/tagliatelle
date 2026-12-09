package b

type Inner struct {
	Name string `json:"NAME"`
}

type Sample struct {
	GoodCaseBadOmit Inner  `json:"GOOD_CASE_BAD_OMIT,omitempty"` // want `json\(omitempty\): has no effect on non-pointer struct`
	BadCaseBadOmit  Inner  `json:"badCaseBadOmit,omitempty"`     // want `json\(omitempty\): has no effect on non-pointer struct` `json\(upperSnake\): got 'badCaseBadOmit' want 'BAD_CASE_BAD_OMIT'`
	GoodCasePtr     *Inner `json:"GOOD_CASE_PTR,omitempty"`
}
