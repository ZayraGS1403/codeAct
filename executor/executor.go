package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

/* proposito general de la clase executor.go
Esta clase define la estructura Executor, que es responsable de ejecutar código Python de manera segura y controlada.
El Executor utiliza un contexto con un tiempo de espera para evitar que los scripts se ejecuten indefinidamente.

 Crea archivos temporales para almacenar el código Python, ejecuta el código utilizando el comando adecuado según
 el sistema operativo, y captura tanto la salida estándar como los errores.
 Además, maneja la truncación de la salida si esta es demasiado larga y proporciona mensajes de error claros en
 caso de fallos o expiraciones.
*/

// establece un limite de bytes para la salida del script para evitar respuestas excesivamente largas
const maxOutputBytes = 4096 // 4KB

// estructura Executor con un campo Timeout que define el tiempo máximo permitido para la ejecución
type Executor struct {
	Timeout time.Duration
}

// newExecutor crea uno nuevo Executor con el tiempo de espera especificado. Este tiempo de espera se
// utiliza para limitar la duración de la ejecución del código Python, asegurando que los scripts no se
// ejecuten indefinidamente y que el sistema pueda manejar situaciones en las que el código pueda quedar
// atrapado en un bucle o tardar demasiado en completarse.
func NewExecutor(timeOut time.Duration) *Executor {
	return &Executor{Timeout: timeOut}
}

// pythonCmd retorna el python ejecutable segun el sistema operativo
// windows tipicamente  "python"; linux/macOs por defecto "python3"
func pythonCmd() string {
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}

// Run crea un archivo python temporal y lo ejecuta
// retorna el output combinado de stdout y stderr, o un error si la ejecución falla o expira.
// El código se escribe en un archivo temporal que se elimina después de la ejecución.
// Si la salida es demasiado larga, se trunca para evitar respuestas excesivamente largas.
func (e *Executor) Run(code string) (string, error) {
	//crea un contexto con timeout
	ctx, cancel := context.WithTimeout(context.Background(), e.Timeout)
	defer cancel()

	//escribe codigo temporal para scripts de multiples lineas
	tmpFile, err := os.CreateTemp("", "dataagent_*.py")
	if err != nil {
		return "", fmt.Errorf("fallo creacion archivo temporal: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(code); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("fallo al escribir el script temporal: %w", err)
	}
	tmpFile.Close()

	cmd := exec.CommandContext(ctx, pythonCmd(), tmpFile.Name())

	//buffers para capturar output y errores
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	//combina output
	combined := stdout.String()
	if stderr.Len() > 0 {
		if combined != "" {
			combined += "\n"
		}
		combined += stderr.String()
	}

	// trunca si esta muy largo
	if len(combined) > maxOutputBytes {
		combined = combined[:maxOutputBytes] + "\n.. [Truncated output]"
	}

	if ctx.Err() == context.DeadlineExceeded {
		return combined, fmt.Errorf("ejecucion expirada despues %v", e.Timeout)
	}

	if err != nil {
		return combined, fmt.Errorf("error salida: %w\nOutput: \n%s", err, combined)
	}
	return combined, nil
}
