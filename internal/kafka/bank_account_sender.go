package kafka

type BankAccountSender struct {
	*Sender
}

func NewBankAccountSender(brokers []string) (*BankAccountSender, error) {
	sender, err := NewSender(brokers, "bank-accounts-created")
	if err != nil {
		return nil, err
	}
	return &BankAccountSender{sender}, nil
}
