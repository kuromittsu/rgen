package process

import (
	"github.com/kuromittsu/rgen/core"
	"github.com/kuromittsu/rgen/select_type"
)

func IvSelection(source *select_type.ItemSource) *ProcessResult {

	sourceValue := source.GetSourceRequirement()
	result := core.RandStringBytesMaskImpr(sourceValue, 16)
	return &ProcessResult{
		value:   result,
		message: "",
		err:     nil,
	}
}
