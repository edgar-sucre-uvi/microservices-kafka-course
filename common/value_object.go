package common

type ValueID struct {
	value string
}

func (id ValueID) String() string {
	return id.value
}
