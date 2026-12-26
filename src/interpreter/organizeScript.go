package interpreter

import (
	"github.com/notmax6677/pine-config/src/actions"
	"github.com/notmax6677/pine-config/src/error"
	"github.com/notmax6677/pine-config/src/syntax"
)

func organize(script string) {
	// list of commands, strings that will later be processed
	var commands []string

	// temporary command where characters will be loaded, and when the whole thing is loaded, reset it
	var command string

	// reading comment, when on, don't record/sort characters
	readingComment := false
	// reading quote, when on, dont change characters or anything
	readingQuote := false

	// loop to go over every character in script
	for _, letter := range script {
		// get currently indexed character
		char := string(letter)

		// if found beginning of quote and not in a comment and reading quote is false
		if char == syntax.Keys["QUOTE"] && !readingComment && readingQuote == false {
			readingQuote = true // enable reading quote
			command += char
			continue
		} else if char == syntax.Keys["QUOTE"] && !readingComment && readingQuote == true { // if found end of quote and not in a comment and reading quote is false
			readingQuote = false // disable reading quote
			command += char
			continue
		}

		// if reading a quote, just add the character
		if readingQuote {
			command += char
			continue
		}

		// if found beginning of comment
		if char == syntax.Keys["STARTCOMMENT"] {
			readingComment = true // enable reading comment
			continue
		} else if char == syntax.Keys["ENDCOMMENT"] {
			readingComment = false // disable reading comment
			continue
		}

		// if not reading a comment
		if !readingComment {
			// if hit ENDCOMMAND char
			if char == syntax.Keys["ENDCOMMAND"] {
				// append new object to list of strings, which is commands
				commands = append(commands, command)
				// reset command back to empty string
				command = ""
			} else if char != " " && char != "\n" && char != "\r" && char != "\t" { // if the character isnt a space, newline, or tab, then add it
				// otherwise add character to command
				command += char
			}
		}
	}
	// if there's something left over, it never got ended
	if command != "" {
		error.RunError("MissingEnd")
	}

	// run commands by passing them to the actions module and letting it handle it now
	actions.RunActions(commands)
}
