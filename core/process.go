package core

// func ProcessKeySelection(source *select_type.ItemSource) (string, string, error) {

// 	item, err := select_type.ViewKeySelection()
// 	if err != nil {
// 		return "", "", err
// 	}
// 	sourceValue := source.GetSourceRequirement()
// 	result := RandStringBytesMaskImpr(sourceValue, int(item.Value))

// 	return result, fmt.Sprintf("Key : %s\n", selectKeyResult.Name), nil
// }

// func processSelectIv(source *selectSource) (string, string, error) {

// 	sourceValue := getSource(source)
// 	result := randStringBytesMaskImpr(sourceValue, 16)
// 	return result, "", nil
// }

// func processSelectCustomLength(source *selectSource) (string, string, error) {

// 	inputLengthResult, err := viewInputLength()
// 	if err != nil {
// 		return "", "", err
// 	}
// 	length, err := strconv.Atoi(inputLengthResult)
// 	if err != nil {
// 		return "", "", err
// 	}
// 	sourceValue := getSource(source)
// 	result := randStringBytesMaskImpr(sourceValue, length)
// 	return result, fmt.Sprintf("Input length : %s\n", inputLengthResult), nil
// }
