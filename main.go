package main

import (
	"fmt"

	"github.com/notmax6677/pine-config/src/interpreter"
)

func main() {
	interpreter.RunScript("./example.pine")

	year, found := interpreter.GetNumber("year")
	fmt.Println(year, found)

	month, found := interpreter.GetNumber("month")
	fmt.Println(month, found)

	string1, found := interpreter.GetString("string1")
	fmt.Println(string1, found)

	string3, found := interpreter.GetString("string3")
	fmt.Println(string3, found)

	string4, found := interpreter.GetString("string4")
	fmt.Println(string4, found)

	interpreter.SetNumber("set_number_test", 1.23456)

	interpreter.SetString("set_string_test", "The quick brown fox jumps over the lazy dog")

	err := interpreter.Save("./saved.pine")
	fmt.Println(err)
}
