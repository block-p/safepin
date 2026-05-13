package config

import (
	"log"
	"os"
	"path"

	"github.com/joho/godotenv"
)

var envLog = log.New(os.Stdout, "ENV : ", log.LstdFlags)

func InitEnvs(RootPath string, filenames ...string) {

	var envfiles []string
	for _, v := range filenames {
		envfiles = append(envfiles, path.Join(RootPath, v))
		envLog.Println("env file:", v, "added.")
	}

	err := godotenv.Load()
	if err != nil {
		envLog.Fatal("Error loading .env file", err)
	}

}
