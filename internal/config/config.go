package config

import (
	"os"

	"github.com/joho/godotenv"
)

type S3Config struct {
	AccessKey  string
	SecretKey  string
	Endpoint   string
	CdnBaseUrl string
}
type AwsConfig struct {
	AccessKey     string
	SecretKey     string
	DefaultRegion string
	Bucket        string
	QueueUrl      string
	S3Config
}

type Config struct {
	PORT               string
	Env                string
	DbUrl              string
	JwtSecret          string
	Aws                AwsConfig
	RedisUrl           string
	LambdaFunctionName string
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

	cdnUrl := os.Getenv("AWS_CDN_BASE_URL")
	if cdnUrl == "" {
		panic("AWS_CDN_BASE_URL is required")
	}

	redisUrl := os.Getenv("REDIS_URL")
	if redisUrl == "" {
		panic("REDIS_URL is required")
	}

	s3AccessKey := os.Getenv("AWS_S3_ACCESS_KEY_ID")
	if s3AccessKey == "" {
		panic("AWS_S3_ACCESS_KEY_ID is required")
	}

	s3SecretKey := os.Getenv("AWS_S3_SECRET_ACCESS_KEY")
	if s3SecretKey == "" {
		panic("AWS_S3_SECRET_ACCESS_KEY is required")
	}

	s3Endpoint := os.Getenv("AWS_S3_ENDPOINT")
	if s3Endpoint == "" {
		panic("AWS_S3_ENDPOINT is required")
	}

	lambdaFunctionName := os.Getenv("LAMBDA_FUNCTION_NAME")
	if lambdaFunctionName == "" {
		lambdaFunctionName = "video-worker-dispatcher"
	}

	return Config{
		PORT:      port,
		Env:       env,
		DbUrl:     dbUrl,
		JwtSecret: jwtSecret,
		Aws: AwsConfig{
			AccessKey:     awsAccessKey,
			SecretKey:     awsSecretKey,
			DefaultRegion: awsDefaultRegion,
			Bucket:        awsBucket,
			QueueUrl:      awsQueueUrl,
			S3Config: S3Config{
				CdnBaseUrl: cdnUrl,
				AccessKey:  s3AccessKey,
				SecretKey:  s3SecretKey,
				Endpoint:   s3Endpoint,
			},
		},
		RedisUrl:           redisUrl,
		LambdaFunctionName: lambdaFunctionName,
	}
}
