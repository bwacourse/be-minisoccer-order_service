package kafka

import (
	"order-service/config"
	"order-service/controllers/kafka"
	paymentKafka "order-service/controllers/kafka/payment"

	"golang.org/x/exp/slices"
)

type Kafka struct {
	consumer *ConsumerGroup
	kafka    kafka.IRegistryKafka
}

type IKafka interface {
	Register()
}

func NewKafkaConsumer(consumer *ConsumerGroup, kafka kafka.IRegistryKafka) IKafka {
	return &Kafka{consumer: consumer, kafka: kafka}
}

func (k *Kafka) Register() {
	k.paymentHandler()
}

/*
**
** Private Method
**/

func (k *Kafka) paymentHandler() {
	if slices.Contains(config.Config.Kafka.Topics, paymentKafka.PaymentTopic) {
		k.consumer.RegisterHandler(paymentKafka.PaymentTopic, k.kafka.GetPayment().HandlePayment)
	}
}
