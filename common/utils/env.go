package utils

import (
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const projectDirName = "reserve_backend"

func GetEnv() map[string]string {
	env := os.Getenv("ENV")
	fmt.Printf("before : %s\n", env)
	if env == "" {
		env = "dev"
	}
	fmt.Printf("after : %s\n", env)

	re := regexp.MustCompile(`^(.*` + projectDirName + `)`)
	cwd, _ := os.Getwd()
	rootPath := re.Find([]byte(cwd))
	appPath := ""
	if env == "prod" {
		appPath = "/app"
	}
	fmt.Printf("path : %s%s/env/.env.%s\n", appPath, string(rootPath), env)
	appEnv, err := godotenv.Read(appPath + string(rootPath) + "/env/.env." + env)
	if err != nil {
		// log.Fatal("It was not possible to load the .env file.")
		fmt.Println("It was not possible to load the .env file.")
	}

	location, _ := time.LoadLocation("Asia/Seoul")
	time.Local = location

	return appEnv
}

type (
	CommonConfig struct {
		Env  string
		Port int
	}

	DatabaseConfig struct {
		Host   string
		Name   string
		Option string
	}

	TokenConfig struct {
		Expired int
		Secret  string
	}

	Config struct {
		Common   CommonConfig
		Database DatabaseConfig
		Token    TokenConfig
	}
)

var globalConfig *Config = nil

const envVarString string = "ENV_VAR"

func LoadEnv() (*Config, error) {
	if globalConfig != nil {
		return globalConfig, nil
	}

	pwd, _ := os.Getwd()
	envVar := os.Getenv(envVarString)
	if envVar == "" {
		envVar = "dev"
	}

	fmt.Printf("\033[1;41;37mENV: %s\033[0m\n", envVar)

	viper.SetConfigName(fmt.Sprintf("config-%s", envVar)) // config 파일 이름 (확장자 제외) ()
	viper.SetConfigType("yaml")
	viper.AddConfigPath(pwd + "/env") // 디렉토리에서 config-'env'.yaml 파일 찾기

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	viper.AutomaticEnv() // Read in environment variables that match

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	globalConfig = &config

	location, _ := time.LoadLocation("Asia/Seoul")
	time.Local = location

	return globalConfig, nil
}
