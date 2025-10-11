package main

import (
	"fmt"
	"os"
	"time"

	"github.com/kuromittsu/rgen/process"
	"github.com/kuromittsu/rgen/select_type"
)

func main() {

	title()

	sourceSelectResult, err := select_type.ViewSourceSelection()
	if err != nil {
		fmt.Printf("error while select source | %v\n", err)
		os.Exit(0)
	}

	// selectTypeResult, err := viewSelectType()
	typeSelectResult, err := select_type.ViewTypeSelection()
	if err != nil {
		fmt.Printf("error while select type | %v\n", err)
		os.Exit(0)
	}

	var processResult *process.ProcessResult

	switch typeSelectResult.Value {
	case select_type.TYPE_KEY:
		processResult = process.KeySelection(sourceSelectResult)
	case select_type.TYPE_IV:
		processResult = process.IvSelection(sourceSelectResult)
	case select_type.TYPE_CUSTOM_LENGTH:
		processResult = process.CustomLengthSelection(sourceSelectResult)
	default:
		processResult = process.KeySelection(sourceSelectResult)
	}

	if err != nil {
		fmt.Printf("error while running process | %v\n", err)
		os.Exit(0)
	}

	time.Sleep(300)

	fmt.Printf("Source : %s\n", sourceSelectResult.Name)
	fmt.Printf("Type : %s\n", typeSelectResult.Name)
	fmt.Println(processResult.GetMessage())
	fmt.Printf("Result: \n\n%v\n\n", processResult.GetValue())
}
