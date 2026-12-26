package interpreter

import (
	"fmt"
	"os"

	"github.com/notmax6677/pine-config/src/actions"
	"github.com/notmax6677/pine-config/src/syntax"
)

func Save(path string) error {
	// create empty text file
	var text = ""

	// iterate through numbers first
	for _, number := range actions.Numbers {
		// append it to text file
		text += fmt.Sprintf("%s%s%s%s%s%s%v%s\n",
			syntax.Keys["CREATEVAR"], syntax.Keys["COMMANDSPLIT"], syntax.Keys["NUMTYPE"], syntax.Keys["COMMANDSPLIT"],
			number.Name, syntax.Keys["COMMANDSPLIT"], number.Value, syntax.Keys["ENDCOMMAND"])
	}

	// iterate through strings now
	for _, str := range actions.Strings {
		// append it to text file
		text += fmt.Sprintf("%s%s%s%s%s%s%s%s%s%s\n",
			syntax.Keys["CREATEVAR"], syntax.Keys["COMMANDSPLIT"], syntax.Keys["STRINGTYPE"], syntax.Keys["COMMANDSPLIT"],
			str.Name, syntax.Keys["COMMANDSPLIT"], syntax.Keys["QUOTE"], str.Value, syntax.Keys["QUOTE"], syntax.Keys["ENDCOMMAND"])
	}

	// try write the file and return error message
	return os.WriteFile(path, []byte(text), 0644)
}
