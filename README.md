# Task Agent Go - Prueba de Concepto CodeAct

## Descripción General

Task Agent Go es un agente de línea de comandos desarrollado en Go que demuestra el paradigma **Code-as-Action (CodeAct)**.

En lugar de responder únicamente con texto, el agente interpreta solicitudes del usuario, genera código ejecutable (scripts `.bat` en Windows), ejecuta dichas acciones y devuelve el resultado.

Este proyecto fue diseñado como una **Prueba de Concepto (PoC)** enfocada en claridad, funcionalidad y facilidad de explicación técnica.

---

## Funcionalidades

### Comandos Directos

- Mostrar menú de ayuda
- Mostrar fecha y hora actual
- Listar archivos de la carpeta actual
- Buscar texto dentro de archivos permitidos
- Generar resumen de archivos

### Acciones Basadas en Código (CodeAct)

El agente puede generar y ejecutar scripts dinámicos para:

- Listar archivos
- Mostrar fecha y hora
- Buscar texto en archivos
- Generar resumen de archivos

### Modo Lenguaje Natural

El comando `auto` permite instrucciones simples como:

```bash
go run main.go auto quiero un resumen de prueba.txt
```

## Ejemplos de Uso

### Ayuda

```bash
go run main.go ayuda
```

### Listar archivos

```bash
go run main.go listar
```

### Buscar texto

```bash
go run main.go buscar prueba.txt palabras
```

### Resumen de archivo

```bash
go run main.go resumen prueba.txt
```

### Ejecución CodeAct

```bash
go run main.go script resumen prueba.txt
```

### Modo automático

```bash
go run main.go auto quiero un resumen de prueba.txt
```

---

## Cómo se Implementa Code-as-Action

Este proyecto sigue el paradigma CodeAct mediante el siguiente flujo:

1. El usuario proporciona una tarea
2. El agente interpreta la solicitud
3. El agente genera código ejecutable dinámicamente
4. El código se ejecuta localmente
5. La salida es capturada y mostrada al usuario

Esto permite acciones transparentes, reproducibles y fáciles de inspeccionar.

---

## Decisiones Técnicas

- Desarrollado completamente en Go
- Interfaz CLI por simplicidad y rapidez
- Uso de scripts `.bat` en Windows como acciones ejecutables
- Detección de intención basada en reglas
- Sin dependencias externas de modelos IA
- Enfoque local y de facil ejecución

---

## Tipos de Archivo Permitidos

```text
.txt
.log
.csv
.json
.md
.go
.yaml
.yml
.xml
.html
.css
.js
```

---

## Posibles Mejoras Futuras

- Interfaz web
- Soporte para Linux/macOS
- Integración con modelos locales o cloud
- Comprensión más avanzada de lenguaje natural
- Edición automática de archivos
- Automatización de flujos de trabajo

---

## Autor

Proyecto desarrollado como desafío técnico utilizando Go por Karla Revelo.