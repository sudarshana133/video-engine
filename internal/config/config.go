package config

import (
	"os"

	"github.com/joho/godotenv"
)

type AwsConfig struct {
	Endpoint      string
	AccessKey     string
	SecretKey     string
	DefaultRegion string
	Bucket        string
	QueueUrl      string
	CdnBaseUrl    string
}

type Config struct {
	PORT      string
	Env       string
	DbUrl     string
	JwtSecret string
	Aws       AwsConfig
	RedisUrl  string
}

func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is required")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		panic("DB_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("JWT_SECRET is required")
	}

	awsEndpoint := os.Getenv("AWS_ENDPOINT_URL")
	if awsEndpoint == "" {
		panic("AWS_ENDPOINT_URL is required")
	}

	awsAccessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	if awsAccessKey == "" {
		panic("AWS_ACCESS_KEY_ID is required")
	}

	awsSecretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	if awsSecretKey == "" {
		panic("AWS_SECRET_ACCESS_KEY is required")
	}

	awsDefaultRegion := os.Getenv("AWS_DEFAULT_REGION")
	if awsDefaultRegion == "" {
		awsDefaultRegion = "us-east-1"
	}

	awsBucket := os.Getenv("AWS_BUCKET")
	if awsBucket == "" {
		panic("AWS_BUCKET is required")
	}

	awsQueueUrl := os.Getenv("AWS_QUEUE_URL")
	if awsQueueUrl == "" {
		panic("AWS_QUEUE_URL is required")
	}

	awsCdnUrl := os.Getenv("AWS_CDN_BASE_URL")
	if awsCdnUrl == "" {
		panic("AWS_CDN_BASE_URL is required")
	}

	redisUrl := os.Getenv("REDIS_URL")
	if redisUrl == "" {
		panic("REDIS_URL is required")
	}

	return Config{
		PORT:      port,
		Env:       env,
		DbUrl:     dbUrl,
		JwtSecret: jwtSecret,
		Aws: AwsConfig{
			Endpoint:      awsEndpoint,
			AccessKey:     awsAccessKey,
			SecretKey:     awsSecretKey,
			DefaultRegion: awsDefaultRegion,
			Bucket:        awsBucket,
			QueueUrl:      awsQueueUrl,
			CdnBaseUrl:    awsCdnUrl,
		},
		RedisUrl: redisUrl,
	}
}
