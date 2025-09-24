package main

import (
	"strings"

	"github.com/manifoldco/promptui"
)

type selectKeyKey int

const (
	BYTES_16 selectKeyKey = 16
	BYTES_24 selectKeyKey = 24
	BYTES_32 selectKeyKey = 32
)

type selectKey struct {
	Name   string
	Desc   string
	Length int
	Key    selectKeyKey
}

func viewSelectKey() (*selectKey, error) {

	keys := []selectKey{
		{Name: "16 bytes", Desc: "This corresponds to an AES-128 key, meaning the key is 128 bits long (16 bytes * 8 bits/byte = 128 bits)", Length: 16, Key: BYTES_16},
		{Name: "24 bytes", Desc: "This corresponds to an AES-192 key, meaning the key is 192 bits long (24 bytes * 8 bits/byte = 192 bits)", Length: 24, Key: BYTES_24},
		{Name: "32 bytes", Desc: "This corresponds to an AES-256 key, meaning the key is 256 bits long (32 bytes * 8 bits/byte = 256 bits)", Length: 32, Key: BYTES_32},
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
