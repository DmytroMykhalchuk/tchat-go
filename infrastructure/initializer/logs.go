package initializer

import (
	"os"

	"github.com/rs/zerolog/log"
)

func InitLogs() {
	file, _ := os.Create("app.log")
	log.Logger = log.Output(file)
}
