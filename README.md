# pine-config

pine-config is a small config language developed in Go, for Go. it's kinda like JSON, just a lot simpler: you keep your values in a `.pine` file and load them into your code when it runs. you can also change them while it's running and save them back to a file

it's pretty minimal, but it's open to everyone to build off and modify

## why use it

if your project has a ton of variables, they tend to pile up at the start of every Go file and clutter your code. with this you can move them all into their own files instead

it's sort of like a primitive header file where you keep your constants, except the values get read when the program runs, so you can change them without having to rebuild anything

some things it'd be good for:

- **messages**, like a list of all your error messages, or all the text in your program
- **physics values** for a simulation, like gravity, friction and bounce
- **weights and biases** for a small neural network
- **game balancing**, like player speed, enemy health and damage
- **settings**, like the window size, title and volume

e.g:
```
< physics.pine >

var:num:Gravity:-9.81;
var:num:Friction:0.4;
var:num:Bounce:0.5;
```

```
< errors.pine >

var:str:FileNotFound:"error: could not find that file";
var:str:BadInput:"error: that is not a valid number";
```

## how to use

for starters, run this inside your Go project to install it:

```
go get github.com/notmax6677/pine-config
```

then put a `.pine` file in your project folder and load it

e.g:
```go
import (
  "fmt"
  "github.com/notmax6677/pine-config/src/interpreter" // import the interpreter
)

func main() {
  // run your scripts, you can load as many as you want
  interpreter.RunScript("./physics.pine")
  interpreter.RunScript("./errors.pine")

  // get a value by its name, found is false if it doesn't exist
  gravity, found := interpreter.GetNumber("Gravity")
  fmt.Println(gravity, found) // -9.81 true

  message, found := interpreter.GetString("FileNotFound")
  fmt.Println(message, found) // error: could not find that file true

  // change a value, or create it if it doesn't exist yet
  interpreter.SetNumber("Friction", 0.8)
  interpreter.SetString("Planet", "Earth")

  // save everything to a file
  err := interpreter.Save("./saved.pine")
  if err != nil {
    fmt.Println(err)
  }
}
```

a few things to know about saving:

- it saves every value you've loaded or created, even if they came from different files
- it replaces the whole file, so if you save over a file that has comments in it, they'll be gone
- changes only stay in memory until you save them

if you want all the values at once, `interpreter.ExportObjects()` gives you two lists, Numbers & Strings, where each item has a Name and a Value

### example

there's an example in the repo that you can try by downloading it and running `go run .`

- `example.pine` is the file that gets loaded
- `main.go` reads some values from it, then adds a new number and a new string
- `saved.pine` is what it saves at the end

so if you compare the two `.pine` files, you'll see that `saved.pine` has everything from `example.pine`, plus `set_number_test` and `set_string_test`, but without the comments

## syntax

creating a variable is pretty simple;

`var:type:name:value;`

the type is either `str` for strings or `num` for numbers, and anything between `<` and `>` is a comment

```
< this is a comment >

var:str:car:"mercedes benz";
var:num:year:2022;
```

strings need to have quotes around them, and everything inside the quotes is kept exactly as it is, so you can use spaces, `:`, `;` and so on. the only thing you can't put inside a string is another `"`

outside of quotes, all spaces and newlines get ignored, so you can lay out your file however you want

all the symbols and keywords are in `src/syntax/keys.go`, and you can change them from your own code if you don't like them, just do it before you load any scripts:

```go
import "github.com/notmax6677/pine-config/src/syntax"

syntax.Keys["CREATEVAR"] = "let" // now it's let:num:year:2022;
```
