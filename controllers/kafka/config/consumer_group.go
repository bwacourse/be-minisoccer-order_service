package kafka

import (
	"context"
	"order-service/config"
	"time"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type (
	TopicName string
	Handler   func(ctx context.Context, message *sarama.ConsumerMessage) error
)

type ConsumerGroup struct {
	handler map[TopicName]Handler
}

func NewConsumerGroup() *ConsumerGroup {
	return &ConsumerGroup{handler: make(map[TopicName]Handler)}
}

func (c *ConsumerGroup) Setup(sarama sarama.ConsumerGroupSession) error {
	logrus.Infof("[ConsumerGroup] Setup consumer group")
	return nil
}

func (c *ConsumerGroup) Cleanup(sarama sarama.ConsumerGroupSession) error {
	logrus.Infof("[ConsumerGroup] Cleanup consumer group")
	return nil
}

func (c *ConsumerGroup) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	messages := claim.Messages() // Get messages from the claim

	// Consume messages
	for message := range messages {
		logrus.Infof("[ConsumerGroup] Consume claim: %v", message)

		// Get handler for the message topic
		handler, ok := c.getHandler(TopicName(message.Topic))

		if !ok {
			logrus.Errorf("[ConsumerGroup] handler for topic '%s' is not registered", message.Topic)

			continue
		}

		var err error

		maxRetry := config.Config.Kafka.MaxRetry // Get max retry from config

		// Retry looping
		for attempt := 1; attempt <= maxRetry; attempt++ {
			// Handle message
			err = handler(context.Background(), message)

			if err == nil {
				break
			}

			logrus.Errorf("[ConsumerGroup] error handling message on %s, attempt %d: %v", message.Topic, attempt, err)

			if attempt == maxRetry {
				logrus.Errorf("[ConsumerGroup] max retry reached, message will be ignored")
			}
		}

		if err != nil {
			logrus.Errorf("[ConsumerGroup] error handling message on %s: %v", message.Topic, err)
			return err
		}

		// Mark message as processed
		session.MarkMessage(message, time.Now().UTC().String())
	}

	return nil
}

func (c *ConsumerGroup) RegisterHandler(topic TopicName, handler Handler) {
	c.handler[topic] = handler

	logrus.Infof("[ConsumerGroup] Register handler for topic '%s'", topic)
}

/*
**
** Private Method
**/

func (c *ConsumerGroup) getHandler(topic TopicName) (Handler, bool) {
	h, ok := c.handler[topic]

	return h, ok
}

func (c *ConsumerGroup) hasTopic(topic TopicName) bool {
	_, ok := c.handler[topic]

	return ok
}

func (c *ConsumerGroup) topicList() []TopicName {
	topics := make([]TopicName, 0, len(c.handler))

	for topic := range c.handler {
		topics = append(topics, topic)
	}

	return topics
}
