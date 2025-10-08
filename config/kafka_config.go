package config

import (
	"cloud_music/common/constants"
	"cloud_music/common/custom"
	. "cloud_music/global"
	"github.com/segmentio/kafka-go"
)

func initKafka() {
	conn, err := kafka.Dial("tcp", Config.Kafka.Addresses[0])
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	kafkaTopics := []kafka.TopicConfig{
		{
			Topic:             constants.MUSIC_VIEW_TOPIC,
			NumPartitions:     2,
			ReplicationFactor: 1},
		{
			Topic:             constants.MUSIC_COMPLETE_RATE_TOPIC,
			NumPartitions:     2,
			ReplicationFactor: 1,
		},
	}
	err = conn.CreateTopics(kafkaTopics...)
	if err != nil {
		panic(err)
	}
	Logger.Info("kafka client init success")
	kafkaOperatorMap := make(map[string]*custom.KafkaOperator)
	// 创建kafka生产者和消费者
	// 音乐播放次数TOPIC
	kafkaOperatorMap[constants.MUSIC_VIEW_TOPIC] = &custom.KafkaOperator{
		Writer: &kafka.Writer{
			Addr:         kafka.TCP(Config.Kafka.Addresses...),
			Topic:        constants.MUSIC_VIEW_TOPIC,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireNone,
			Async:        Config.Kafka.Async,
		},
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: Config.Kafka.Addresses,
			Topic:   constants.MUSIC_VIEW_TOPIC,
			GroupID: constants.MUSIC_VIEW_GROUP,
		}),
	}
	// 完播率TOPIC
	kafkaOperatorMap[constants.MUSIC_COMPLETE_RATE_TOPIC] = &custom.KafkaOperator{
		Writer: &kafka.Writer{
			Addr:         kafka.TCP(Config.Kafka.Addresses...),
			Topic:        constants.MUSIC_COMPLETE_RATE_TOPIC,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireNone,
			Async:        Config.Kafka.Async,
		},
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: Config.Kafka.Addresses,
			Topic:   constants.MUSIC_COMPLETE_RATE_TOPIC,
			GroupID: constants.MUSIC_COMPLETE_RATE_GROUP,
		}),
	}

	KafkaOperators = kafkaOperatorMap

}
