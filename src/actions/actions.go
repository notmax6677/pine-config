package actions

import (
	"fmt"
	"strconv"

	"github.com/notmax6677/pine-config/src/error"
	"github.com/notmax6677/pine-config/src/syntax"
)

// run given commands and actions
func RunActions(actions []string) {
	// where all of the actions will be loaded when they are sorted through
	var organizedActions [][]string

	// iterate thru list of actions
	for i := 0; i < len(actions); i++ {
		// array/slice of sections
		var sections []string

		// section where characters will be added to
		var section string

		// reading a quote
		var readingQuote = false

		// if a string has quotes (necessary syntax)
		var hasQuotes = false

		// iterate through characters of action
		for _, letter := range actions[i] {
			// create character
			char := string(letter)

			// if you run into a quote symbol
			if char == syntax.Keys["QUOTE"] && !readingQuote {
				readingQuote = true
				hasQuotes = true
				continue
			} else if char == syntax.Keys["QUOTE"] && readingQuote {
				readingQuote = false
				continue
			}

			// if not currently reading a quote
			if !readingQuote {
				// if character is equivalent to the split key character
				if char == syntax.Keys["COMMANDSPLIT"] {
					// append what has been gathered of the actions
					sections = append(sections, section)
					// reset section variable back to empty string
					section = ""
				} else { // otherwise
					// continue normally and add character to current section
					section += char
				}
			} else {
				section += char // just add the character
			}
		}

		// append what has been gathered of the actions
		sections = append(sections, section)

		// if it's a string but it has no quotes, show an error and skip it
		if len(sections) > 1 && sections[1] == syntax.Keys["STRINGTYPE"] && !hasQuotes {
			error.RunError("MissingQuotes")
			continue
		}

		// add sections of action to all organized actions
		organizedActions = append(organizedActions, sections)
	}

	// iterate through the newly collected data of actions
	for i := 0; i < len(organizedActions); i++ {
		// attempt to execute each one
		executeAction(organizedActions[i])
	}
}

// executes a given action, which is passed on in the form of a slice/array of indexed strings
func executeAction(action []string) {
	// switch through the first item of the action to see the type of the action
	switch action[0] {
	default:
		error.RunError("UnknownCommand")
	// create variable action
	case syntax.Keys["CREATEVAR"]:
		// if length of action is 4
		if len(action) == 4 && action[2] == "" {
			error.RunError("MissingName")
		} else if len(action) == 4 {
			// if variable type is string
			if action[1] == syntax.Keys["STRINGTYPE"] {
				// call create string function and pass value
				CreateString(action[2], action[3])
			} else if action[1] == syntax.Keys["NUMTYPE"] { // if variable type is number
				// attempt to convert value from string
				convertedValue, err := strconv.ParseFloat(action[3], 64)

				// if encountered no errors during conversion
				if err == nil {
					CreateNumber(action[2], convertedValue) // create number with created value
				} else { // if an error has been found
					fmt.Println(err) // print the error
				}
			} else {
				// run variable creation error
				error.RunError("InvalidTypeCreation")
			}
		} else { // otherwise
			error.RunError("InsufficientParams") // run variable creation error
		}
	}
}
