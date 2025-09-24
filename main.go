package main

import (
	"fmt"
	"os"
	"time"
)

func main() {

	fmt.Println("=====================================")
	fmt.Println("RGEN (RANDOM GENERATOR)")
	fmt.Println("=====================================")

	var result string
	var message string
	var err error

	selectSourceResult, err := viewSelectSource()
	if err != nil {
		fmt.Printf("error while select source | %v\n", err)
		os.Exit(0)
	}

	selectTypeResult, err := viewSelectType()
	if err != nil {
		fmt.Printf("error while select type | %v\n", err)
		os.Exit(0)
	}

	switch selectTypeResult.Key {
	case TYPE_KEY:
		result, message, err = processSelectKey(selectSourceResult)
	case TYPE_IV:
		result, message, err = processSelectIv(selectSourceResult)
	case TYPE_CUSTOM_LENGTH:
		result, message, err = processSelectCustomLength(selectSourceResult)
	default:
		result, message, err = processSelectKey(selectSourceResult)
	}

	if err != nil {
		fmt.Printf("error while running process | %v\n", err)
		os.Exit(0)
	}

	time.Sleep(300)

	fmt.Printf("Source : %s\n", selectSourceResult.Name)
	fmt.Printf("Type : %s\n", selectTypeResult.Name)
	fmt.Println(message)
	fmt.Printf("Result: \n\n%v\n\n", result)
}
