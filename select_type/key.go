package select_type

import (
	"strings"

	"github.com/manifoldco/promptui"
)

const (
	BYTES_16 ValueKey = 16
	BYTES_24 ValueKey = 24
	BYTES_32 ValueKey = 32
)

type ValueKey int

type ItemKey struct {
	Name   string
	Desc   string
	Length int
	Value  ValueKey
}

func ViewKeySelection() (*ItemKey, error) {

	keys := []ItemKey{
		{Name: "16 bytes", Desc: "This corresponds to an AES-128 key, meaning the key is 128 bits long (16 bytes * 8 bits/byte = 128 bits)", Length: 16, Value: BYTES_16},
		{Name: "24 bytes", Desc: "This corresponds to an AES-192 key, meaning the key is 192 bits long (24 bytes * 8 bits/byte = 192 bits)", Length: 24, Value: BYTES_24},
		{Name: "32 bytes", Desc: "This corresponds to an AES-256 key, meaning the key is 256 bits long (32 bytes * 8 bits/byte = 256 bits)", Length: 32, Value: BYTES_32},
	}

	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}?",
		Active:   "\U0001F511 {{ .Name | cyan }} ({{ .Length | red }})",
		Inactive: "  {{ .Name | cyan }}",
		Selected: "\U0001F511 {{ .Name | blue }} ({{ .Length | red }})",
		Details: `
--------- Key Length ----------
{{ "Name:" | faint }}	{{ .Name }}
{{ "Desc.:" | faint }}	{{ .Desc }}
{{ "Length:" | faint }}	{{ .Length }}
		`,
	}

	searcher := func(input string, index int) bool {
		key := keys[index]
		name := strings.Replace(strings.ToLower(key.Name), " ", "", -1)
		input = strings.Replace(strings.ToLower(input), " ", "", -1)

		return strings.Contains(name, input)
	}

	prompt := promptui.Select{
		Label:        "Key length",
		Items:        keys,
		Templates:    templates,
		Searcher:     searcher,
		HideSelected: true,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	return &keys[i], nil
}
