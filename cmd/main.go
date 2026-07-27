package cmd

import (
	"context"
	"fmt"
	"net/http"
	"order-service/clients"
	"order-service/common/response"
	"order-service/config"
	"order-service/constants"
	"order-service/domain/models"
	"order-service/middlewares"
	"order-service/repositories"
	"order-service/routes"
	"order-service/services"
	"os"
	"os/signal"
	"syscall"
	"time"

	controllers "order-service/controllers/http"
	kafka "order-service/controllers/kafka"
	kafkaConfig "order-service/controllers/kafka/config"

	"github.com/IBM/sarama"
	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var command = &cobra.Command{
	Use:   "field",
	Short: "Order management commands",
	Long:  "Manage orders in the system",
	Run: func(cmd *cobra.Command, args []string) {
		// Command implementation goes here
		_ = godotenv.Load() // Load environment variables from .env file
		config.Init()
		db, err := config.InitDatabase()

		if err != nil {
			panic(err)
		}

		loc, err := time.LoadLocation("Asia/Jakarta")
		if err != nil {
			panic(err)
		}
		time.Local = loc

		err = db.AutoMigrate(&models.Order{}, &models.OrderField{}, &models.OrderHistory{})

		if err != nil {
			panic(err)
		}

		client := clients.NewClientRegistry()

		repository := repositories.NewRegistryRepository(db)
		service := services.NewRegistryService(repository, client)
		controller := controllers.NewRegistryController(service)

		serveHttp(controller, client)
		serverKafkaConsumer(service)
	},
}

func Run() {
	err := command.Execute()

	if err != nil {
		panic(err)
	}
}

/*
**
** Private Method
**/

func serveHttp(controller controllers.IRegistryController, client clients.IClientRegistry) {
	router := gin.Default()
	router.Use(middlewares.HandlePanic())
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, response.Response{
			Status:  constants.Error,
			Message: fmt.Sprintf("Path %s", http.StatusText(http.StatusNotFound)),
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Response{
			Status:  constants.Success,
			Message: "Welcome to Field Service",
		})
	})

	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-service-name, x-request-at, x-api-key")

		// Stop request for OPTIONS method
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204) // set status 204 No Content

			return
		}

		c.Next()
	})

	lmt := tollbooth.NewLimiter(config.Config.RateLimiterMaxRequest, &limiter.ExpirableOptions{
		DefaultExpirationTTL: time.Duration(config.Config.RateLimiterTimeSecond) * time.Second,
	})

	router.Use(middlewares.RateLimiter(lmt))

	group := router.Group("/api/v1")
	route := routes.NewRegistryRoute(controller, client, group)

	route.Serve()

	go func() {
		port := fmt.Sprintf(":%d", config.Config.Port)

		router.Run(port)
	}()
}

func serverKafkaConsumer(service services.IRegistryService) {
	kafkaConsumerConfig := sarama.NewConfig()

	kafkaConsumerConfig.Consumer.MaxWaitTime = time.Duration(config.Config.Kafka.MaxWaitTimeInMs) * time.Millisecond
	kafkaConsumerConfig.Consumer.MaxProcessingTime = time.Duration(config.Config.Kafka.MaxProcessingTimeInMs) * time.Millisecond
	kafkaConsumerConfig.Consumer.Retry.Backoff = time.Duration(config.Config.Kafka.BackoffTimeInMs) * time.Millisecond

	kafkaConsumerConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	kafkaConsumerConfig.Consumer.Offsets.AutoCommit.Enable = true
	kafkaConsumerConfig.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second

	kafkaConsumerConfig.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{
		sarama.NewBalanceStrategyRoundRobin(),
	}

	brokers := config.Config.Kafka.Brokers
	groupID := config.Config.Kafka.GroupID
	topics := config.Config.Kafka.Topics

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, kafkaConsumerConfig)

	if err != nil {
		logrus.Errorf("failed to create consumer group: %v", err)
		return
	}

	defer consumerGroup.Close()

	kafkaRegistry := kafka.NewRegistryKafka(service)
	consumer := kafkaConfig.NewConsumerGroup()
	kafkaConsumer := kafkaConfig.NewKafkaConsumer(consumer, kafkaRegistry)

	kafkaConsumer.Register()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	go func() {
		for {
			err = consumerGroup.Consume(ctx, topics, consumer)

			if err != nil {
				logrus.Errorf("failed to consume kafka: %v", err)
				panic(err)
			}

			if ctx.Err() != nil {
				return
			}
		}
	}()

	logrus.Infoln("Kafka consumer started successfully")

	<-signals

	logrus.Infoln("Kafka consumer is shutting down...")
}
