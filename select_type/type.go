package select_type

import (
	"strings"

	"github.com/manifoldco/promptui"
)

const (
	TYPE_KEY ValueType = iota
	TYPE_IV
	TYPE_CUSTOM_LENGTH
)

type ValueType int

type ItemType struct {
	Name  string
	Desc  string
	Value ValueType
}

func ViewTypeSelection() (*ItemType, error) {

	types := []ItemType{
		{Name: "Encrypt Key", Desc: "Specially generated for encryption key", Value: TYPE_KEY},
		{Name: "Encrypt IV", Desc: "Specially generated for initialization vector (iv)", Value: TYPE_IV},
		{Name: "Custom Length", Desc: "You can input custom length", Value: TYPE_CUSTOM_LENGTH},
	}

	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}?",
		Active:   "\U000027A4 {{ .Name | cyan }}",
		Inactive: "  {{ .Name | cyan }}",
		Selected: "\U000027A4 {{ .Name | blue }}",
		Details: `
--------- Type ----------
{{ "Name:" | faint }}	{{ .Name }}
{{ "Desc.:" | faint }}	{{ .Desc }}
		`,
	}

	searcher := func(input string, index int) bool {
		key := types[index]
		name := strings.Replace(strings.ToLower(key.Name), " ", "", -1)
		input = strings.Replace(strings.ToLower(input), " ", "", -1)

		return strings.Contains(name, input)
	}

	prompt := promptui.Select{
		Label:        "Key length",
		Items:        types,
		Templates:    templates,
		Searcher:     searcher,
		HideSelected: true,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	return &types[i], nil
}
