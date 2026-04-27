package main

import (
	"fmt"     // Para imprimir mensajes en la consola
	"os"      // Para acceder a los argumentos de la línea de comandos
	"os/exec" // Para ejecutar comandos del sistema
	"strings" // Para manipular cadenas de texto
	"time"    // Para obtener la fecha y hora actual
)

func main() {
	showBanner()
	if len(os.Args) < 2 {
		fmt.Println("No ingresaste una tarea.")
		fmt.Println("Usa: go run main.go ayuda")
		return
	}

	task := os.Args[1] // := para declarar la variable y asignarle valor

	if task == "ejecutar" {
		if len(os.Args) < 3 {
			fmt.Println("Uso: go run main.go ejecutar comando")
			return
		}

		task = os.Args[2]

		// mover argumentos una posición
		os.Args = append([]string{os.Args[0], os.Args[2]}, os.Args[3:]...)
	}

	if task == "ayuda" {
		showHelp()
		return
	}

	if task == "fecha" {
		showDate()
		return
	}

	if task == "listar" {
		listFiles()
		return
	}

	if task == "buscar" {
		searchText()
		return
	}

	if task == "resumen" {
		summarizeFile()
		return
	}

	if task == "script" {
		runScriptAction()
		return
	}

	if task == "auto" {
		runAutoAction()
		return
	}

	fmt.Println("No entiendo la tarea:", task)
}

func showHelp() {
	fmt.Println("Comandos disponibles:")
	fmt.Println("------------------------------------")
	fmt.Println("- ayuda")
	fmt.Println("- fecha")
	fmt.Println("- listar")
	fmt.Println("- buscar archivo texto")
	fmt.Println("- resumen archivo")
	fmt.Println("- script listar|fecha|buscar|resumen")
	fmt.Println("- auto instruccion natural")
	fmt.Println("------------------------------------")
	fmt.Println("Ejemplo:")
	fmt.Println("go run main.go auto quiero un resumen de prueba.txt")
}

func showDate() {
	now := time.Now()
	fmt.Println("Fecha y hora actual:", now)
}

func listFiles() {
	files, err := os.ReadDir(".") // Lee el contenido de la carpeta actual, devolviendo una lista de archivos encontrados (file) y un error (err) en caso de que suceda

	if err != nil { // nil es vacío / sin valor
		showError(fmt.Sprintf("Error al leer la carpeta: %v", err))
		return
	}

	fmt.Println("Archivos encontrados:")

	for _, file := range files { // Declaración de for
		fmt.Println("-", file.Name())
	}
}

func searchText() {
	if len(os.Args) < 4 {
		fmt.Println("Uso: go run main.go buscar archivo texto")
		return
	}

	fileName := os.Args[2]
	searchText := os.Args[3]

	if !isTextFile(fileName) {
		fmt.Println("El archivo seleccionado no es un archivo de texto permitido, intente nuevamente.")
		return
	}

	content, err := os.ReadFile(fileName) // Lee el contenido de un archivo, devolviendo el contenido (content) y un error (err) en caso de que suceda

	if err != nil {
		showError(fmt.Sprintf("Error leyendo archivo: %v", err))
		return
	}

	text := string(content) // Convierte el contenido del archivo de bytes a una cadena de texto

	if strings.Contains(text, searchText) {
		fmt.Println("Texto encontrado ✓")
	} else {
		fmt.Println("Texto no encontrado X")
	}
}

func summarizeFile() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: go run main.go resumen archivo")
		return
	}

	fileName := os.Args[2]

	if !isTextFile(fileName) {
		fmt.Println("El archivo seleccionado no es un archivo de texto permitido, intente nuevamente.")
		return
	}

	content, err := os.ReadFile(fileName)

	if err != nil {
		showError(fmt.Sprintf("Error leyendo archivo: %v", err))
		return
	}

	text := string(content)

	lines := len(strings.Split(text, "\n")) // Divide el texto en líneas utilizando el salto de línea como separador
	words := len(strings.Fields(text))      // Divide el texto en palabras utilizando espacios en blanco como separadores
	chars := len(text)                      // Cuenta caracteres totales

	fmt.Println("Resumen del archivo:", fileName)
	fmt.Println("Líneas:", lines)
	fmt.Println("Palabras:", words)
	fmt.Println("Caracteres:", chars)
}

func isTextFile(fileName string) bool {
	allowedExtensions := []string{
		".txt",
		".log",
		".csv",
		".json",
		".md",
		".go",
		".yaml",
		".yml",
		".xml",
		".html",
		".css",
		".js",
	}

	fileName = strings.ToLower(fileName)

	for _, extension := range allowedExtensions {
		if strings.HasSuffix(fileName, extension) { // Revisa la extensión del archivo, devolviendo true si el nombre del archivo termina con alguna de las extensiones permitidas
			return true
		}
	}

	return false
}

func runScriptAction() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: go run main.go script accion")
		return
	}

	action := os.Args[2] // Lee la acción despues de "script"

	var commandText string // Crea una variable vacía donde guardaremos el código del script

	switch action {
	case "listar":
		commandText = "@echo off\ndir\nexit /b 0"

	case "fecha":
		commandText = "@echo off\necho Fecha actual: %DATE% %TIME%\nexit /b 0"

	case "buscar":
		if len(os.Args) < 5 {
			fmt.Println("Uso: go run main.go script buscar archivo texto")
			return
		}

		fileName := os.Args[3]
		searchText := os.Args[4]

		if !isTextFile(fileName) {
			fmt.Println("El archivo seleccionado no es un archivo de texto permitido, intente nuevamente.")
			return
		}

		commandText = fmt.Sprintf(
			"@echo off\nfindstr /C:\"%s\" \"%s\"\nif %%errorlevel%%==0 (\n  echo.\n  echo Texto encontrado ✓\n) else (\n  echo Texto no encontrado X\n)\nexit /b 0",
			searchText,
			fileName,
		)

	case "resumen":
		if len(os.Args) < 4 {
			fmt.Println("Uso: go run main.go script resumen archivo")
			return
		}

		fileName := os.Args[3]

		if !isTextFile(fileName) {
			fmt.Println("El archivo seleccionado no es un archivo de texto permitido, intente nuevamente.")
			return
		}

		lines, words, chars, size, err := getFileSummary(fileName)

		if err != nil {
			showError(fmt.Sprintf("Error generando resumen: %v", err))
			return
		}

		commandText = fmt.Sprintf(
			"@echo off\necho Resumen del archivo: %s\necho Lineas: %d\necho Palabras: %d\necho Caracteres: %d\necho Tamano en bytes: %d\nexit /b 0",
			fileName,
			lines,
			words,
			chars,
			size,
		)

	default:
		fmt.Println("Acción de script no soportada:", action)
		return
	}

	scriptName := "agent_action.bat"

	err := os.WriteFile(scriptName, []byte(commandText), 0644) // Crea un archivo temporal y adentro escribe el comando generado, devolviendo un error (err) en caso de que suceda

	if err != nil {
		showError(fmt.Sprintf("Error creando script: %v", err))
		return
	}

	cmd := exec.Command("cmd", "/C", "call", scriptName) // Ejecuta el script usando Windows CMD

	output, err := cmd.CombinedOutput() // Ejecuta el comando y captura la salida combinada de stdout (salida normal) y stderr (errores)

	if err != nil {
		showError(fmt.Sprintf("Error ejecutando script: %v", err))
		fmt.Println(string(output))
		os.Remove(scriptName) // Borra el archivo temporal del script despues de ejecutarlo
		return
	}

	showSection("CODIGO GENERADO")
	fmt.Println(commandText)
	fmt.Println()
	showSection("RESULTADO")
	fmt.Println(string(output))
	showSuccess("Accion ejecutada correctamente")

	os.Remove(scriptName)
}

func runAutoAction() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: go run main.go auto instruccion")
		return
	}

	instruction := strings.Join(os.Args[2:], " ") // Une todas las palabras de la instrucción
	instructionLower := strings.ToLower(instruction)

	fmt.Println("Instrucción recibida:", instruction)
	fmt.Println("Analizando intención...")

	if strings.Contains(instructionLower, "listar") || strings.Contains(instructionLower, "archivos") {
		fmt.Println("Intención detectada: listar archivos")
		os.Args = []string{os.Args[0], "script", "listar"}
		runScriptAction()
		return
	}

	if strings.Contains(instructionLower, "fecha") || strings.Contains(instructionLower, "hora") {
		fmt.Println("Intención detectada: mostrar fecha")
		os.Args = []string{os.Args[0], "script", "fecha"}
		runScriptAction()
		return
	}

	if strings.Contains(instructionLower, "buscar") {
		fileName := findTextFileInInstruction(os.Args[2:])               // Busca dentro de la instrucción una palabra que parezca archivo de texto
		searchText := findSearchTextInInstruction(os.Args[2:], fileName) // Busca la palabra que quieres encontrar dentro del archivo

		if fileName == "" || searchText == "" {
			fmt.Println("No pude identificar el archivo o el texto a buscar")
			fmt.Println("Ejemplo: go run main.go auto buscar palabras en prueba.txt")
			return
		}

		fmt.Println("Intención detectada: buscar texto en archivo")
		os.Args = []string{os.Args[0], "script", "buscar", fileName, searchText}
		runScriptAction()
		return
	}

	if strings.Contains(instructionLower, "resumen") || strings.Contains(instructionLower, "resumir") {
		fileName := findTextFileInInstruction(os.Args[2:])

		if fileName == "" {
			fmt.Println("No pude identificar el archivo para resumir")
			fmt.Println("Ejemplo: go run main.go auto resumen prueba.txt")
			return
		}

		fmt.Println("Intención detectada: generar resumen de archivo")
		os.Args = []string{os.Args[0], "script", "resumen", fileName}
		runScriptAction()
		return
	}

	fmt.Println("No pude identificar una acción soportada")
	fmt.Println("Prueba con: listar, fecha, buscar o resumen")
}

func findTextFileInInstruction(words []string) string {
	for _, word := range words {
		if isTextFile(word) {
			return word
		}
	}

	return ""
}

func findSearchTextInInstruction(words []string, fileName string) string {
	for index, word := range words {
		lowerWord := strings.ToLower(word)

		if lowerWord == "buscar" {
			for nextIndex := index + 1; nextIndex < len(words); nextIndex++ {
				candidate := words[nextIndex]
				lowerCandidate := strings.ToLower(candidate)

				if candidate == fileName {
					continue
				}

				if isTextFile(candidate) {
					continue
				}

				if lowerCandidate == "en" || lowerCandidate == "archivo" {
					continue
				}

				return candidate
			}
		}
	}

	return ""
}

func getFileSummary(fileName string) (int, int, int, int64, error) { // Devuelve lines, words, chars, size, err
	content, err := os.ReadFile(fileName)

	if err != nil {
		return 0, 0, 0, 0, err
	}

	text := string(content)

	lines := len(strings.Split(text, "\n"))
	words := len(strings.Fields(text))
	chars := len(text)

	fileInfo, err := os.Stat(fileName)

	if err != nil {
		return 0, 0, 0, 0, err
	}

	size := fileInfo.Size()

	return lines, words, chars, size, nil
}

/* Funciones estéticas */

func showBanner() {
	fmt.Println("====================================")
	fmt.Println("     TASK AGENT GO - CODEACT")
	fmt.Println("====================================")
	fmt.Println("Agente CLI con acciones ejecutables")
	fmt.Println()
}

func showSection(title string) {
	fmt.Println()
	fmt.Println("====================================")
	fmt.Printf("        %s\n", title) // Permite formatear el título centrado
	fmt.Println("====================================")
}

func showSuccess(message string) {
	fmt.Println("[OK]", message)
}

func showError(message string) {
	fmt.Println("[ERROR]", message)
}
