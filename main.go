package main

import (
	"CodeAct/agent"
	"CodeAct/config"
	"CodeAct/executor"
	"CodeAct/llm"
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
)

/*
	proposito general de la clase main.go

Esta clase es el punto de entrada de la aplicación. Carga la configuración, inicializa el cliente de Gemini,
crea el agente y ejecutor, y luego entra en un bucle para recibir entradas del usuario. El usuario puede escribir

	peticiones para el agente, que procesará las solicitudes utilizando el modelo de lenguaje Gemini y devolverá respuestas.
	También se manejan comandos especiales como "exit" para salir y "clear" para resetear la memoria del agente.
*/
func main() {
	fmt.Println("Bienvenido al agente")
	fmt.Println("---------------------")

	configuration, err := config.Load()
	if err != nil {
		fmt.Println("Error al cargar la configuracion", err)
		os.Exit(1)
	}

	fmt.Printf("Configuracion cargada exitosamente:\nModel: %s\nTimeout: %v\n", configuration.GeminiModel, configuration.ExecTimeOut)

	ctx := context.Background()
	gemini, err := llm.NewGeminiClient(ctx, configuration.GeminiApiKey, configuration.GeminiModel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error en Gemini Client:%v\n", err)
		os.Exit(1)
	}

	//crear el agente
	executor := executor.NewExecutor(configuration.ExecTimeOut)
	ag := agent.NewAgent(gemini, executor)

	// Bucle para recibir entradas del usuario
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Escribe tu peticion o 'salir' para salir, o 'limpiar' para resetear la memoria:")
	fmt.Println()

	// El bucle continúa hasta que el usuario decida salir escribiendo "exit" o "quit". Si el usuario escribe "clear", se resetea la memoria del agente. Para cualquier otra entrada, se procesa la solicitud a través del agente y se muestra la respuesta.
	for {
		fmt.Print("Usuario > ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		switch strings.ToLower(input) {
		case "salir", "quit", "exit":
			fmt.Println("\n Chao pescao")
			return
		case "clear", "limpiar":
			ag.Reset()
			fmt.Println("\n Memoria limpia")
			continue
		}
		result, err := ag.Run(input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\n Error: %v\n\n", err)
			continue
		}
		fmt.Printf("\n Repuesta del Agent : \n%s\n\n", result)
	}

}
