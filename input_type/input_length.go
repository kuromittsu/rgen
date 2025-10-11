package input_type

import (
	"errors"
	"strconv"

	"github.com/manifoldco/promptui"
)

type ItemInputLength struct {
	Value string
}

func ViewLengthInput() (*ItemInputLength, error) {

	validate := func(input string) error {
		if len(input) < 1 {
			return errors.New("required")
		}
		_, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			return errors.New("input must be type number")
		}
		return nil
	}

	prompt := promptui.Prompt{
		Label:       "Number",
		Validate:    validate,
		Default:     "32",
		HideEntered: true,
	}

	result, err := prompt.Run()
	if err != nil {
		return &ItemInputLength{}, err
	}

	return &ItemInputLength{
		Value: result,
	}, nil
}
