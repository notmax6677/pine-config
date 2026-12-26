package interpreter

import "github.com/notmax6677/pine-config/src/actions"

// set the value of a number by its name
func SetNumber(name string, newValue float64) {

	// the number exists
	foundNumber := false

	// iterate thru every number
	for i, number := range actions.Numbers {
		// if the name matches, change its value
		if number.Name == name {
			actions.Numbers[i].Value = newValue
			foundNumber = true
		}
	}

	// if the number doesnt exist in the file
	if !foundNumber {
		actions.CreateNumber(name, newValue)
	}

}

// set the value of a string by its name
func SetString(name string, newValue string) {

	// the string exists
	foundString := false

	// iterate thru every string
	for i, str := range actions.Strings {
		// if the name matches, change its value
		if str.Name == name {
			actions.Strings[i].Value = newValue
			foundString = true
		}
	}

	// if the string doesnt exist in the file
	if !foundString {
		actions.CreateString(name, newValue)
	}

}
