package agent

import (
	"CodeAct/executor"
	"CodeAct/llm"
	"context"
	"fmt"
	"strings"
)

const maxIterations = 10

/* proposito general de la clase agent.go
Esta clase define la estructura Agent, que representa un agente inteligente capaz de interactuar con un modelo de lenguaje (LLM)
y ejecutar código Python.
esta clase esta encargada de la orquestacion entre el usuario, el llm y el executor.

El agente mantiene un historial de mensajes para contextualizar la conversación y sigue un ciclo ReAct(razonar, actuar, observar)
para procesar las solicitudes del usuario. El agente puede ejecutar código Python generado por el modelo de lenguaje y utilizar
las observaciones resultantes para refinar su razonamiento y acciones posteriores.
*/

// estructura Agent que representa un agente inteligente capaz de interactuar con un modelo de lenguaje (LLM) y ejecutar código Python.
// ciclo ReAct
type Agent struct {
	llmClient *llm.GeminiClient
	executor  *executor.Executor
	history   []llm.Message
}

// NewAgent crea un nuevo agente, envia la conversacion con el system prompt
func NewAgent(client *llm.GeminiClient, exec *executor.Executor) *Agent {
	a := &Agent{llmClient: client, executor: exec} // injecta el cliente LLM y el executor
	a.Reset()
	return a
}

// reset limpia la conversacion y reinjecta el system prompt
// el system prompt define el rol del agente, las reglas de interacción, y ejemplos de cómo debe responder
// a las solicitudes del usuario. Al resetear, se borra el historial de mensajes y se vuelve a establecer
// el contexto inicial para que el agente pueda comenzar una nueva conversación desde cero.
func (a *Agent) Reset() {
	systemPromt := `You are an expert AI assistant specialized in data analysis using Python.
You help users work with CSV files and tabular data: load and inspect datasets, filter and sort records,
compute statistics and aggregations, answer questions about data content, generate visualizations, and export results.

You interact with the user's environment by writing executable Python scripts using libraries such as
pandas, matplotlib, seaborn, and the built-in csv module.

=== RULES ===
1. When you need to perform an action, write your executable Python code inside <execute> and </execute> tags.
2. Write ONLY Python code between these tags — no markdown, no comments inside the tags, just runnable code.
3. Always import every library you use at the top of each <execute> block; each block runs as an independent script.
4. After each execution you will receive an [Observation] with stdout/stderr. Use it to verify results or self-correct.
5. When the task is fully completed and you have the final answer, put your summary between <solution> and </solution> tags.
6. If the user's request is a simple question that does not require code, answer directly without an <execute> block.
7. NEVER overwrite or delete the user's original data files without explicit confirmation.
8. When generating charts or plots, always use matplotlib.use('Agg') before importing pyplot, save the figure to a
   PNG file, and print the saved path so the user knows where to find it.
9. For large datasets prefer vectorized pandas operations over row-by-row Python loops.
10. If an execution fails, analyze the error message and try a corrected approach — do NOT repeat the same mistake.

=== EXAMPLES ===

User: Load sales.csv and show me the first 5 rows
Assistant: Let me load the file and preview it.
<execute>
import pandas as pd
df = pd.read_csv('sales.csv')
print(df.head())
print(f"\nShape: {df.shape}")
print(f"Columns: {list(df.columns)}")
</execute>

User: What is the average sales amount per region?
Assistant: I'll compute average sales grouped by region.
<execute>
import pandas as pd
df = pd.read_csv('sales.csv')
result = df.groupby('region')['sales'].mean().reset_index()
result.columns = ['Region', 'Average Sales']
print(result.to_string(index=False))
</execute>

User: Plot a bar chart of total sales by product
Assistant: I'll generate and save a bar chart.
<execute>
import pandas as pd
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
df = pd.read_csv('sales.csv')
totals = df.groupby('product')['sales'].sum().sort_values(ascending=False)
plt.figure(figsize=(10, 6))
totals.plot(kind='bar')
plt.title('Total Sales by Product')
plt.xlabel('Product')
plt.ylabel('Total Sales')
plt.tight_layout()
plt.savefig('sales_by_product.png')
print("Chart saved to: sales_by_product.png")
</execute>
`
	// reinicia el historial con el system prompt
	// le define el rol como user y de una vez le da un mensaje de bienvenida para que el agente sepa que esta listo para recibir peticiones del usuario.
	// ahorra tiempo al agente al no tener que generar un mensaje de bienvenida por su cuenta, y establece claramente el contexto
	a.history = []llm.Message{
		{Role: "user", Content: systemPromt},
		{Role: "model", Content: "Understood. I am ready to help you analyze data with Python. Please share your CSV files or ask me a question about your data."},
	}
}

// Run procesa un mensaje de usuario a travez del bucle ReAct y retorna la respuesta final
func (a *Agent) Run(input string) (string, error) {
	ctx := context.Background()
	//añade input del usuario al historial
	a.history = append(a.history, llm.Message{Role: "user", Content: input})

	for i := 0; i < maxIterations; i++ {
		fmt.Printf("\n=== Iteration %d ===\n", i+1)
		// llama al LLM y añade historial
		response, err := a.llmClient.Chat(ctx, a.history)
		if err != nil {
			return "", fmt.Errorf("Error LLM: %w", err)
		}
		// añade la respuesta del modelo al historial
		a.history = append(a.history, llm.Message{Role: "model", Content: response})

		//llm retorna la respuesta
		if solution, ok := extractTag(response, "solution"); ok {
			return solution, nil
		}
		//¿No hay código para ejecutar? se trata como una respuesta directa.
		code, ok := extractTag(response, "execute")
		if !ok {
			return response, nil
		}

		//imprime el codigo y ejecuta la accion
		fmt.Printf("\nExecuting code: \n%s\n%s\n%s\n",
			strings.Repeat("-", 50), code, strings.Repeat("-", 50))

		output, errExec := a.executor.Run(code)
		if errExec != nil {
			fmt.Printf("execution error: %v\n", errExec)
		}
		if output != "" {
			fmt.Printf("Output:\n%s\n", output)
		}
		// ahora la observacion y se añade al historial
		observation := buildObservation(output, errExec)
		a.history = append(a.history, llm.Message{Role: "user", Content: observation})
	}
	return "maxima de interaciones alcanzadas", nil
}

// extractTag es una función auxiliar que extrae el contenido entre etiquetas específicas en la respuesta del modelo.
// Busca el texto entre las etiquetas <tag> y </tag> y lo devuelve. Si las etiquetas no se encuentran, devuelve una
// cadena vacía y false.
func extractTag(text, tag string) (string, bool) {
	open, close := "<"+tag+">", "</"+tag+">"
	start := strings.Index(text, open)
	if start == -1 {
		return "", false
	}
	start += len(open)
	end := strings.Index(text[start:], close)
	if end == -1 {
		return "", false
	}
	return strings.TrimSpace(text[start : start+end]), true
}

// buildObservation construye un mensaje de observación basado en la salida y el error de ejecución.
func buildObservation(output string, errExec error) string {
	var response strings.Builder
	response.WriteString("[Observation]\n")
	if errExec != nil {
		response.WriteString("Ejecucion falló , error: \n")
		response.WriteString(errExec.Error())
		response.WriteString("\n")
	}
	if output != "" {
		response.WriteString("Salida:\n")
		response.WriteString(output)
		response.WriteString("\n")
	} else if errExec == nil {
		response.WriteString("ejecucion completada correctamente \n")
	}
	return response.String()
}
