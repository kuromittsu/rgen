package main

import (
	"strings"

	"github.com/manifoldco/promptui"
)

type selectSourceKey int

const (
	WITH_NUMBER selectSourceKey = iota
	WITH_UPPERCASE
	WITH_UPPERCASE_NUMBER
)

type selectSource struct {
	Name string
	Desc string
	Key  selectSourceKey
}

func viewSelectSource() (*selectSource, error) {

	sources := []selectSource{
		{Name: "+ number", Desc: "Default lowercase + number", Key: WITH_NUMBER},
		{Name: "+ uppercase", Desc: "Default lowercase + uppercase", Key: WITH_UPPERCASE},
		{Name: "+ number & uppercase", Desc: "Default lowercase + uppercase + number", Key: WITH_UPPERCASE_NUMBER},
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
