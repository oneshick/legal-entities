package kafka

type LegalEntitySender struct {
	*Sender
}

func NewLegalEntitySender(brokers []string) (*LegalEntitySender, error) {
	sender, err := NewSender(brokers, "legal-entities-created")
	if err != nil {
		return nil, err
	}
	return &LegalEntitySender{sender}, nil
}
