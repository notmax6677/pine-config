package interpreter

import "github.com/notmax6677/pine-config/src/actions"

// list of objects
type objectList struct {
	Numbers []actions.NumberVariable
	Strings []actions.StringVariable
}

// exports all created objects
func ExportObjects() objectList {
	// return objects
	return objectList{Numbers: actions.Numbers, Strings: actions.Strings}
}
