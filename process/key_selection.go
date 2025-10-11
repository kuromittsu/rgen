package process

import (
	"fmt"

	"github.com/kuromittsu/rgen/core"
	"github.com/kuromittsu/rgen/select_type"
)

func KeySelection(source *select_type.ItemSource) *ProcessResult {

	selectValue, err := select_type.ViewKeySelection()
	if err != nil {
		return &ProcessResult{
			err: err,
		}
	}
	sourceValue := source.GetSourceRequirement()
	result := core.RandStringBytesMaskImpr(sourceValue, int(selectValue.Value))

	return &ProcessResult{
		value:   result,
		message: fmt.Sprintf("Key : %s\n", selectValue.Name),
		err:     nil,
	}
}
