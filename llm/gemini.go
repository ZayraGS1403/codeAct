package llm

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

/* proposito general de la clase gemini.go
Esta clase define un cliente para interactuar con el modelo de lenguaje Gemini de Google.
Proporciona una estructura Message para representar los mensajes en la conversación, y una
 estructura GeminiClient que encapsula la lógica para enviar mensajes al modelo y recibir respuestas.

 El método Chat convierte los mensajes en el formato esperado por la API de Gemini, realiza la llamada a
  la API y devuelve la respuesta generada por el modelo.

*/
// Message representa un mensaje en la conversación con el modelo de lenguaje.
type Message struct {
	Role    string
	Content string
}

// GeminiClient es un cliente para interactuar con el modelo de lenguaje Gemini de Google.
type GeminiClient struct {
	client *genai.Client
	model  string
}

// NewGeminiClient crea un nuevo cliente de Gemini con la configuración proporcionada.
func NewGeminiClient(ctx context.Context, apiKey, model string) (*GeminiClient, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		return nil, fmt.Errorf("Error creando gemini client: %w", err)
	}

	return &GeminiClient{
		client: client,
		model:  model,
	}, nil
}

// Chat envía una serie de mensajes al modelo de lenguaje Gemini y devuelve la respuesta generada.
func (g *GeminiClient) Chat(ctx context.Context, messages []Message) (string, error) {
	contents := make([]*genai.Content, 0, len(messages))
	// Gemini API espera que los mensajes del sistema se traten como mensajes de usuario, por lo que se ajusta el rol en consecuencia.
	for _, message := range messages {
		role := message.Role
		if role == "system" {
			role = "user"
		} // cada mensaje se convierte en un contenido para la API de Gemini
		contents = append(contents, &genai.Content{
			Role:  role,
			Parts: []*genai.Part{genai.NewPartFromText(message.Content)},
		})
	}
	// creatividad
	temp := float32(0.2)
	// configuración de generación de contenido
	cfg := &genai.GenerateContentConfig{
		Temperature:     &temp,
		MaxOutputTokens: 8192,
	}

	// llamada a la api
	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, cfg)
	if err != nil {
		return "", fmt.Errorf("error generando contentido: %w", err)
	}

	// extraer el texto de la respuesta
	text := resp.Text()
	if text == "" {
		return "", fmt.Errorf("Respuesta vacia")
	}
	return text, nil
}
