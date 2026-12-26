# pine-config
 
pine-config is a small config language developed in Go, for Go. it's kinda like JSON, just a lot simpler: you keep your values in a `.pine` file and load them into your code when it runs
 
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
 
var:str:FileNotFound:could#not#find#that#file;
var:str:BadInput:that#is#not#a#valid#number;
```
 
## how to use
 
for starters, download the repo and put a `.pine` file in your project folder

e.g:
```go
import (
  "fmt"
  "github.com/notmax6677/pine-configinterpreter" // import the interpreter
)
 
func main() {
  // run your scripts, you can load as many as you want
  interpreter.RunScript("./physics.pine")
  interpreter.RunScript("./errors.pine")
 
  objects := interpreter.ExportObjects() // get objects that were created with your scripts
 
  fmt.Println(objects.Numbers[0].Name)  // Gravity
  fmt.Println(objects.Numbers[0].Value) // -9.81
}
```
 
within objects you will find two fields; Numbers & Strings
 
they're in the same order as in your scripts, and both have a Name and Value field, but the value is either `string` or `float64` depending on the type
 
if you have a lot of variables, it's easier to put them in a map so you can get them by name:
 
```go
numbers := map[string]float64{}
 
for _, number := range objects.Numbers {
  numbers[number.Name] = number.Value
}
 
fmt.Println(numbers["Friction"]) // 0.4
 
numbers["Friction"] = 0.8 // you can also change them while the program runs
```
 
changing a value only lasts until the program closes, it doesn't get saved back to the `.pine` file
 
## syntax
 
creating a variable is pretty simple;
 
`var:type:name:value;`
 
the type is either `str` for strings or `num` for numbers, and anything between `<` and `>` is a comment
 
the language filters out all spaces and newlines upon the start of interpretation
so something like
`var:st r:ca r: mer c e d es;`
would convert to
`var:str:car:mercedes;`
 
if you want to use spaces within the string's value, you may use an alias, named `"SPACECHAR"` in `keys.go`, it defaults to `#`
 
so
 
`var:str:car:hello#world;`
 
the value of this variable named `car` would be `"hello world"`
 
this also means you can't use `:`, `;`, `<`, `>` or `#` inside a string, because the language uses them for itself
