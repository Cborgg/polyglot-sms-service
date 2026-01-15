package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/IBM/sarama"
	"github.com/sms-store/internal/model"
	"github.com/sms-store/internal/service"
)

type KafkaConsumer struct {
	brokers  []string
	topic    string
	group    string
	service  service.SmsService
	consumer sarama.ConsumerGroup
}

func NewKafkaConsumer(brokers []string, topic, group string, service service.SmsService) *KafkaConsumer {
	return &KafkaConsumer{
		brokers: brokers,
		topic:   topic,
		group:   group,
		service: service,
	}
}

func (kc *KafkaConsumer) Start() error {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Version = sarama.V2_6_0_0

	consumer, err := sarama.NewConsumerGroup(kc.brokers, kc.group, config)
	if err != nil {
		return err
	}

	kc.consumer = consumer

	ctx := context.Background()
	handler := &consumerGroupHandler{service: kc.service}

	log.Printf("Kafka consumer started, subscribed to topic: %s", kc.topic)

	for {
		if err := consumer.Consume(ctx, []string{kc.topic}, handler); err != nil {
			log.Printf("Error from consumer: %v", err)
			time.Sleep(time.Second * 5)
		}
	}
}

func (kc *KafkaConsumer) Stop() {
	if kc.consumer != nil {
		kc.consumer.Close()
	}
}

type consumerGroupHandler struct {
	service service.SmsService
}

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		var smsMessage model.SmsMessage
		if err := json.Unmarshal(message.Value, &smsMessage); err != nil {
			log.Printf("Error unmarshalling message: %v", err)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := h.service.StoreSms(ctx, &smsMessage); err != nil {
			log.Printf("Error storing SMS: %v", err)
			cancel()
			continue
		}
		cancel()

		session.MarkMessage(message, "")
		log.Printf("Successfully processed message: %s", smsMessage.MessageID)
	}

	return nil
}
