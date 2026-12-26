package actions

// string variable
type StringVariable struct {
	Name string // name

	Value string // string value
}

// number variable, value is float64 for largest possible space
type NumberVariable struct {
	Name string // name

	Value float64 // float64 value
}

// slice of numbers
var Numbers []NumberVariable

// slice of strings
var Strings []StringVariable

// create number variable
func createNumber(name string, value float64) {
	Numbers = append(Numbers, NumberVariable{Name: name, Value: value})
}

// create string variable
func createString(name string, value string) {
	// note: created variable's value is modified new value
	Strings = append(Strings, StringVariable{Name: name, Value: value})
}
