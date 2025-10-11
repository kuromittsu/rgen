package select_type

import (
	"strings"

	"github.com/manifoldco/promptui"
)

const (
	SOURCE_LOWERCASE string = "abcdefghijklmnopqrstuvwxyz"
	SOURCE_UPPERCASE string = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	SOURCE_NUMBER    string = "1234567890"

	WITH_NUMBER ValueSource = iota
	WITH_UPPERCASE
	WITH_UPPERCASE_NUMBER
)

type ValueSource int

type ItemSource struct {
	Name  string
	Desc  string
	Value ValueSource
}

func (i *ItemSource) GetSourceRequirement() string {

	output := SOURCE_LOWERCASE
	switch i.Value {
	case WITH_NUMBER:
		output += SOURCE_NUMBER
	case WITH_UPPERCASE:
		output += SOURCE_UPPERCASE
	case WITH_UPPERCASE_NUMBER:
		output += SOURCE_UPPERCASE
		output += SOURCE_NUMBER
	}
	return output
}

func ViewSourceSelection() (*ItemSource, error) {

	sources := []ItemSource{
		{Name: "+ number", Desc: "Default lowercase + number", Value: WITH_NUMBER},
		{Name: "+ uppercase", Desc: "Default lowercase + uppercase", Value: WITH_UPPERCASE},
		{Name: "+ number & uppercase", Desc: "Default lowercase + uppercase + number", Value: WITH_UPPERCASE_NUMBER},
	}

	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}?",
		Active:   "\U0001F4D1 {{ .Name | cyan }}",
		Inactive: "  {{ .Name | cyan }}",
		Selected: "\U0001F4D1 {{ .Name | blue }}",
		Details: `
--------- Source ----------
{{ "Name:" | faint }}	{{ .Name }}
{{ "Desc.:" | faint }}	{{ .Desc }}
		`,
	}

	searcher := func(input string, index int) bool {
		key := sources[index]
		name := strings.Replace(strings.ToLower(key.Name), " ", "", -1)
		input = strings.Replace(strings.ToLower(input), " ", "", -1)

		return strings.Contains(name, input)
	}

	prompt := promptui.Select{
		Label:        "Source for randomize",
		Items:        sources,
		Templates:    templates,
		Searcher:     searcher,
		HideSelected: true,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	return &sources[i], nil
}
