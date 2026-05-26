package fwdpub

type Publisher struct {
	Output        bool
	PublisherName string
	ProducerName  string
}

func (p *Publisher) MakeProducer(producer string) Publisher {
	_ = "STUB: not implemented"
	return *new(Publisher)
}

// Write
func (p *Publisher) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
