# Microservicio Bancario - Transacciones

Microservicio desarrollado en Go para registrar y consultar transacciones bancarias.

Permite crear movimientos de tipo depósito o retiro y consultar transacciones por rango de fechas mostrando el saldo acumulado (`running_balance`).

---

# Tecnologías utilizadas

- Go 1.22
- Gin Framework
- PostgreSQL 16
- Docker
- Docker Compose
- GORM

---

# Arquitectura

El proyecto utiliza separación por capas:

## Handler

Responsable de recibir peticiones HTTP y devolver respuestas.

## Service

Contiene la lógica de negocio:

- Validaciones
- Cálculo de running_balance

## Repository

Responsable de la comunicación con la base de datos.

---

# Requisitos

Tener instalado:

- Docker
- Docker Compose
- Git

---

# Instalación

Clonar el repositorio:

```bash

git clone https://github.com/Portilla981/tr-bancaria.git

```

# Ingresar al proyecto

```bash
cd tr-bancaria
```

- crear archivo .env y crea las variables de entorno

DB_HOST=db
DB_USER=admin
DB_PASSWORD=admin
DB_NAME=transactions
DB_PORT=5432

# Ejecutar con Docker

- construir y levantar servicios

```bash
docker compose up --build

```

- O si quiere trabajar en segundo plano

```bash
docker compose up -d
```

- Esto iniciará:

* API Go
* Base de datos PostgreSQL

- verificar servicios

```bash
docker ps
```

# API

- La aplicación queda disponible en:
  http://localhost:8080

# Endpoints (utilizando Postman)

- POST
- para hacer transacciones en:
  http://localhost:8080/transactions

ejemplo:

JSON
{
"account_id": 1,
"amount": 5000,
"currency": "COP",
"type": "deposit",
"description": "Depósito prueba"
}

Respuesta:
{
"message":"Transacción creada correctamente"
}

- GET
- Para hacer la consulta en la base de datos

http://localhost:8080/transactions?from=YYYY-MM-DD&to=YYYY-MM-DD

ejemplo:

http://localhost:8080/transactions?from=2026-01-01&to=2026-12-31

Respuesta:
JSON
[
{
"id":1,
"account_id":1,
"amount":5000,
"currency":"COP",
"type":"deposit",
"running_balance":5000
}
]

# Validaciones

- El servicio valida:

* amount mayor a cero

* tipo permitido:
  deposit (Deposito)
  withdrawal (Retiro)
* monedas permitidas:
  COP
  USD
  EUR
