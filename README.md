
Proyecto CODEACT

Agente CLI en Go para análisis de datos que sigue el patrón CodeAct. El agente razona sobre la petición del usuario, genera código Python ejecutable (pandas, matplotlib, seaborn...), lo ejecuta localmente e itera usando el patrón ReAct hasta producir una `<solution>` final.

---

Qué hace el agente

Cuando el usuario hace una petición en lenguaje natural, el agente:

1. Razonamiento: analiza la tarea usando Google Gemini.
2. Escritura: genera código Python ejecutable envuelto en etiquetas `<execute>...</execute>`.
3. Ejecución: ejecuta el script localmente y captura stdout/stderr como una `[Observation]`.
4. Iteración: alimenta la observación al modelo y repite hasta obtener `<solution>` o alcanzar el límite de iteraciones (10).
5. Resultado: devuelve la respuesta final entre `<solution>...</solution>`.

Este ciclo es el patrón ReAct (Reason → Act → Observe), donde la "acción" es siempre código Python ejecutable: la idea central de Code as Action.

Tareas típicas soportadas
- Cargar y previsualizar CSV (`head`, `shape`, `dtypes`).
- Filtrar, ordenar y buscar filas por condiciones.
- Calcular estadísticas y agregaciones.
- Agrupar y resumir por columnas.
- Generar gráficos (PNG) y exportar resúmenes a CSV.

---

Estructura del proyecto (resumen)

```
CodeAct/
├── main.go            # Entrada — bucle CLI
├── agent/
│   └── agent.go       # Bucle ReAct, prompt del sistema, parseo de etiquetas
├── executor/
│   └── executor.go    # Motor de ejecución Python con timeout
├── llm/
│   └── gemini.go      # Cliente Gemini (google.golang.org/genai)
├── config/
│   └── config.go      # Carga variables desde .env
├── go.mod
├── README.md
└── ventas.csv         # dataset de ejemplo (opcional)
```

---

Primeros pasos

Requisitos

| Requisito | Versión |
|---|---|
| Go | ≥ 1.21 |
| Python | ≥ 3.8 (`python` en Windows, `python3` en Linux/macOS) |
| Clave Gemini | ver documentación de Gemini |

Instalación rápida

```bash
git clone <tu-repo-url>
cd CodeAct
go get github.com/joho/godotenv
go get google.golang.org/genai
go mod tidy
pip install pandas matplotlib seaborn
```

Crear `.env` en la raíz con:

```
GEMINI_API_KEY=tu_api_key
GEMINI_MODEL=gemini-2.0-flash
EXEC_TIMEOUT_SECONDS=60
```

Ejecutar el agente:

```bash
go run main.go
```

Comandos interactivos
- Cualquier entrada en lenguaje natural → ejecuta una iteración ReAct.
- `clear` → resetea la memoria del agente (`Agent.Reset()`).
- `exit` / `quit` → sale del programa.

---

Cómo funciona "Código como acción"

1. El modelo responde con un bloque `<execute>`:

```
<execute>
import pandas as pd
df = pd.read_csv('ventas.csv')
print(df.head())
</execute>
```

2. El agente extrae el contenido entre etiquetas con `extractTag` y lo escribe en un archivo temporal `.py`.
3. `Executor.Run` ejecuta ese archivo con el intérprete Python del sistema mediante `exec.CommandContext`, con timeout, y captura stdout/stderr.
4. La salida se envuelve como `[Observation]` y se añade al historial de la conversación.
5. Gemini recibe la observación y puede devolver otro `<execute>` o un `<solution>`.

El código Go no necesita interpretar la lógica Python: sólo ejecuta y reenvía la salida al modelo.

---

Ejemplo de inspección de CSV

Petición de ejemplo:

```
Carga ventas.csv y muestra las 5 primeras filas y el conteo de valores nulos por columna.
```

Bloque Python generado:

```python
import pandas as pd
df = pd.read_csv('ventas.csv')
print(df.head())
print(df.isnull().sum())
```

La `Observation` resultante se utiliza para que el modelo produzca una `<solution>`.



