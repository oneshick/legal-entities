package kafka

import (
	"encoding/json"
	"time"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type CreateMessage struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type Sender struct {
	producer sarama.SyncProducer
	topic    string
}

func NewSender(brokers []string, topic string) (*Sender, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}

	return &Sender{
		producer: producer,
		topic:    topic,
	}, nil
}

func (s *Sender) Send(createMessage CreateMessage) error {
	data, err := json.Marshal(createMessage)
	if err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: s.topic,
		Value: sarama.ByteEncoder(data),
	}

	_, _, err = s.producer.SendMessage(msg)
	if err != nil {
		return err
	}

	logrus.WithFields(logrus.Fields{
		"topic": s.topic,
	}).Infof("Sent message to topic %s: %+v", s.topic, createMessage)
	return nil
}

func (s *Sender) Close() error {
	return s.producer.Close()
}
