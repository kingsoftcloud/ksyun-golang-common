package redis

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"sync"
	"time"
)

// RedisConfig holds the configuration for connecting to Redis.
type Config struct {
	Addr     string //地址
	Password string //密码
	DB       int    //数据库
	Prefix   string //前缀
}

var (
	RedisClient *redis.Client
	RedisConfig Config
	once        sync.Once
)

// 初始化
func InitRedisHelp(config *Config) {
	if config == nil {
		return
	}

	if config.Addr == "" || config.Password == "" {
		return
	}

	once.Do(func() {
		client, _ := newRedisClient(config)
		RedisClient = client
		RedisConfig = *config
	})
}

func newRedisClient(config *Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
		DB:       config.DB,
	})

	// Ping the Redis server to check if the connection is successful
	pong, err := client.Ping(context.Background()).Result()
	if err != nil {
		logrus.Errorf("failed to connect to Redis: %v", err.Error())
		return nil, err
	}
	logrus.Infof("connected to Redis: %v", pong)

	return client, nil
}

// Set sets the specified key and value in Redis with an optional expiration time.
func Set(key string, value interface{}, expiration time.Duration) (bool, error) {
	key = GenerateKey(key)
	err := RedisClient.Set(context.Background(), key, value, expiration).Err()
	if err != nil {
		logrus.Errorf("set occur error:%s,key:%s", err.Error(), key)
		return false, err
	}
	return true, nil
}

func SetNx(key string, value interface{}, expiration time.Duration) (bool, error) {
	key = GenerateKey(key)
	err := RedisClient.SetNX(context.Background(), key, value, expiration).Err()
	if err != nil {
		logrus.Errorf("setNx occur error:%s,key:%s", err.Error(), key)
		return false, err
	}
	return true, nil
}

// Get retrieves the value associated with the specified key from Redis.
func Get(key string) (string, error) {
	key = GenerateKey(key)
	get := RedisClient.Get(context.Background(), key)
	if get.Err() != nil {
		logrus.Errorf("get occur error:%s,key:%s", get.Err().Error(), key)
		return "", get.Err()
	}
	return get.Result()
}

func HSet(key string, value interface{}, expiration time.Duration) (bool, error) {
	key = GenerateKey(key)
	err := RedisClient.HSet(context.Background(), key, value, expiration).Err()
	if err != nil {
		logrus.Errorf("hset occur error:%s,key:%s,value:%v", err.Error(), key, value)
		return false, err
	}
	return true, nil
}

func HSetNx(key, field string, value interface{}) (bool, error) {
	key = GenerateKey(key)
	err := RedisClient.HSetNX(context.Background(), key, field, value).Err()
	if err != nil {
		logrus.Errorf("hSetNx occur error:%s,key:%s,field:%s,value:%v", err.Error(), key, field, value)
		return false, err
	}
	return true, nil
}

func HGet(key string, field string) (string, error) {
	key = GenerateKey(key)
	hGetResult := RedisClient.HGet(context.Background(), key, field)
	if hGetResult.Err() != nil {
		logrus.Errorf("hset occur error,key:%s,field:%s,err:%s", key, field, hGetResult.Err())
	}
	return hGetResult.Result()
}

func HGetAll(key string) (map[string]string, error) {
	key = GenerateKey(key)
	hGetResult := RedisClient.HGetAll(context.Background(), key)
	if hGetResult.Err() != nil {
		logrus.Errorf("hset occur error,key:%s,err:%s", key, hGetResult.Err())
	}
	return hGetResult.Result()
}

// Keys retrieves all keys from Redis.
func Keys(pattern string) ([]string, error) {
	if pattern != "" {
		pattern = GenerateKey(pattern + "*")
	} else {
		pattern = GenerateKey("*")
	}
	keys := RedisClient.Keys(context.Background(), pattern)
	if keys == nil {
		return make([]string, 0), nil
	}
	if keys.Err() != nil {
		logrus.Errorf("keys occur error:%s,pattern:%s", keys.Err().Error(), pattern)
		return make([]string, 0), keys.Err()
	}
	return keys.Result()
}

// Del deletes the specified key from Redis.
func Del(key string) (bool, error) {
	if key == "" {
		return false, errors.New("key is empty")
	}

	key = GenerateKey(key)
	val := RedisClient.Del(context.Background(), key).Val()
	return val == 1, nil
}

// 判断是否存在key
func ContainKey(key string) bool {
	key = GenerateKey(key)
	sliceCmd := RedisClient.Keys(context.Background(), key)
	return sliceCmd != nil && len(sliceCmd.Val()) > 0
}

// generateKey 生成带有前缀的 key
func GenerateKey(key string) string {
	if RedisConfig.Prefix != "" {
		return fmt.Sprintf("%s_%s", RedisConfig.Prefix, key)
	}
	return key
}

// Close closes the Redis client connection.
func Close() error {
	return RedisClient.Close()
}
