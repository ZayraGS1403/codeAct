package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

/* proposito de la clase config.go
Esta clase se encarga de cargar la configuración de la aplicación desde un archivo .env.
Define una estructura Config que contiene los campos necesarios para la configuración,
como la clave de API de Gemini, el modelo a utilizar, el tiempo de espera para la ejecución y la ruta de Python.
El método Load lee las variables de entorno, valida que estén presentes y convierte el
tiempo de espera a un formato adecuado. Si alguna variable de entorno no está definida o si hay un error al convertir el tiempo de espera, se devuelve un error.

*/
// Config representa la configuración de la aplicación, incluyendo la clave de API de Gemini, el modelo a utilizar, el tiempo de espera para la ejecución y la ruta de Python.
type Config struct {
	GeminiApiKey string
	GeminiModel  string
	ExecTimeOut  time.Duration
	PythonPath   string
}

// Load carga la configuración desde el archivo .env y devuelve una instancia de Config.
func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error al cargar .env: %w", err)
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY no definida")
	}

	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		return nil, fmt.Errorf("GEMINI_MODEL no definida")
	}

	timeOut := os.Getenv("EXEC_TIMEOUT_SECONDS")
	if timeOut == "" {
		return nil, fmt.Errorf("Time Out no definida")
	}

	timeOutDuration, err := time.ParseDuration(timeOut + "s")
	if err != nil {
		return nil, fmt.Errorf("Error al convertir Time Out: %w", err)
	}

	return &Config{
		GeminiApiKey: apiKey,
		GeminiModel:  model,
		ExecTimeOut:  time.Duration(timeOutDuration),
	}, nil
}
