package main

import (
	"fmt"
	"strconv"
)

func processSelectKey(source *selectSource) (string, string, error) {

	selectKeyResult, err := viewSelectKey()
	if err != nil {
		return "", "", err
	}
	sourceValue := getSource(source)
	result := randStringBytesMaskImpr(sourceValue, int(selectKeyResult.Key))

	return result, fmt.Sprintf("Key : %s\n", selectKeyResult.Name), nil
}

func processSelectIv(source *selectSource) (string, string, error) {

	sourceValue := getSource(source)
	result := randStringBytesMaskImpr(sourceValue, 16)
	return result, "", nil
}

func processSelectCustomLength(source *selectSource) (string, string, error) {

	inputLengthResult, err := viewInputLength()
	if err != nil {
		return "", "", err
	}
	length, err := strconv.Atoi(inputLengthResult)
	if err != nil {
		return "", "", err
	}
	sourceValue := getSource(source)
	result := randStringBytesMaskImpr(sourceValue, length)
	return result, fmt.Sprintf("Input length : %s\n", inputLengthResult), nil
}
