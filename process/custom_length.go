package process

import (
	"fmt"
	"strconv"

	"github.com/kuromittsu/rgen/core"
	"github.com/kuromittsu/rgen/input_type"
	"github.com/kuromittsu/rgen/select_type"
)

func CustomLengthSelection(source *select_type.ItemSource) *ProcessResult {

	inputValue, err := input_type.ViewLengthInput()
	if err != nil {
		return &ProcessResult{
			err: err,
		}
	}
	length, err := strconv.Atoi(inputValue.Value)
	if err != nil {
		return &ProcessResult{
			err: err,
		}
	}
	sourceValue := source.GetSourceRequirement()
	result := core.RandStringBytesMaskImpr(sourceValue, length)
	return &ProcessResult{
		value:   result,
		message: fmt.Sprintf("Input length : %s\n", inputValue.Value),
		err:     nil,
	}
}
