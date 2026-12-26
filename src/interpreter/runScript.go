package interpreter

import (
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/notmax6677/pine-config/src/error"
	"github.com/notmax6677/pine-config/src/syntax"
)

// run the given pine script
func RunScript(path string) {

	// get file specified in path
	file, err := ioutil.ReadFile(path)

	// if error isn't nil
	if err != nil {
		// print error
		fmt.Print(err)
	} else if !strings.HasSuffix(path, syntax.Keys["FILEXT"]) { // get suffix of name of script and see if it matches with extension
		error.RunError("NoFileExtension")
	} else { // otherwise
		organize(string(file)) // organize file
	}
}
