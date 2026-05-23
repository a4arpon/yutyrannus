package config

import (
	"os"
)

type Config struct {
	AppName    string
	AppVersion string
	LogLevel   string

	// Binary paths
	YtDlpPath   string
	Aria2cPath  string
	FfmpegPath  string
}

func Load() *Config {
	return &Config{
		AppName:    getEnv("APP_NAME", "Yutyrannus"),
		AppVersion: getEnv("APP_VERSION", "0.1.0"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		YtDlpPath:  getEnv("YT_DLP_PATH", "./bin/yt-dlp"),
		Aria2cPath: getEnv("ARIA2C_PATH", "./bin/aria2c"),
		FfmpegPath: getEnv("FFMPEG_PATH", "./bin/ffmpeg"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
