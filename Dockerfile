# Imagen base de Go
FROM golang:1.26

# Directorio de trabajo dentro del contenedor
WORKDIR /app

# Copiar go.mod y go.sum
COPY go.mod go.sum ./

# Descargar dependencias
RUN go mod download

# Copiar todo el código
COPY . .

# Compilar la aplicación
RUN go build -o api
# Exponer puerto
# EXPOSE 8080

# Ejecutar app
# CMD ["./main"]
CMD ["./api"]