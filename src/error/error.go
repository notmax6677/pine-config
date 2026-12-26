package error

import "fmt"

// runs an error message with the given type
func RunError(errType string) {
	// switch statement to iterate through matching types
	switch errType {
	// no file extension
	case "NoFileExtension":
		fmt.Println("None or improper file extension found in given script!")
	// insufficient amount of parameters
	case "InsufficientParams":
		fmt.Println("SYNTAX ERROR: Wrong amount of parameters!")
	// invalid type given during creation
	case "InvalidTypeCreation":
		fmt.Println("SYNTAX ERROR: Invalid type given during variable creation!")
	// a string is missing quotes
	case "MissingQuotes":
		fmt.Println("SYNTAX ERROR: A string's value must be wrapped in quotations!")
	// command is unknown
	case "UnknownCommand":
		fmt.Println("SYNTAX ERROR: Unknown command!")
	// name of variable is missing
	case "MissingName":
		fmt.Println("SYNTAX ERROR: Variable has no name!")
	// the command is missing an end
	case "MissingEnd":
		fmt.Println("SYNTAX ERROR: Missing a ; at the end of a command!")
	}
}
