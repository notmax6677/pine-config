package interpreter

import "github.com/notmax6677/pine-config/src/actions"

// get the value of a number by its name, and the bool is false if it doesn't exist
func GetNumber(name string) (float64, bool) {
	// iterate thru every number
	for _, number := range actions.Numbers {
		// if the name matches, return its value
		if number.Name == name {
			return number.Value, true
		}
	}

	// nothing matched
	return 0, false
}

// get the value of a string by its name, and the bool is false if it doesn't exist
func GetString(name string) (string, bool) {
	// iterate thru every string
	for _, str := range actions.Strings {
		// if the name matches, return its value
		if str.Name == name {
			return str.Value, true
		}
	}

	// nothing matched
	return "", false
}
