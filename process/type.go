package process

type ProcessResult struct {
	value   string
	message string
	err     error
}

func (p *ProcessResult) GetValue() string {
	return p.value
}

func (p *ProcessResult) GetMessage() string {
	return p.message
}

func (p *ProcessResult) GetError() error {
	return p.err
}
