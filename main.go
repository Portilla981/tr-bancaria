package main

import (
	"net/http"

	"github.com/gin-gonic/gin" //Importación de Gin q es el framework a trabajar

	"tr-bancaria/database" // Base de datos en conexión

	"tr-bancaria/handlers" // Conexión a peticiones con el microservicio

	"github.com/joho/godotenv" // Llamado a la extension de lectura de .env

	"tr-bancaria/repositories" // Llamado a las dependencias de la carpeta

	"tr-bancaria/services"
)

func main() {

	godotenv.Load()

	database.ConnectDatabase() // Uso de la base de datos

	// Forma normal de creación las rutas
	// router := gin.Default() // Creación del servidor para la Api

	// // Creación de ruta general cuando se visita localhost
	// router.GET("/", func(c *gin.Context) {

	// 	//Retorno de un archivo Json
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"mensaje": "Microservicio bancario funcionando",
	// 	})

	// })

	// router.POST("/transactions", handlers.CreateTransaction) // Petición para agregar o crear cuentas

	// router.GET("/transactions", handlers.GetTransactions)

	// ============= Dinamización de los procesos ==============

	// Crea el acceso a los datos
	transactionRepository :=
		repositories.NewTransactionRepository(
			database.DB,
		)

	// Creación de la lógica de negocio
	transactionService :=
		services.NewTransactionService(
			transactionRepository,
		)

	// Conecta HTTP con el negocio
	transactionHandler :=
		handlers.NewTransactionHandler(
			transactionService,
		)

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"mensaje": "Microservicio bancario funcionando",
		})

	})

	router.POST(
		"/transactions",
		transactionHandler.CreateTransaction,
	)

	// ============= Consulta Get ===========
	queryRepository :=
		repositories.NewTransactionQueryRepository(
			database.DB,
		)

	queryService :=
		services.NewTransactionQueryService(
			queryRepository,
		)

	queryHandler :=
		handlers.NewTransactionQueryHandler(
			queryService,
		)

	router.GET(
		"/transactions",
		queryHandler.GetTransactions,
	)

	// Inicia de del servidor en la ip 8080 localhost
	router.Run(":8080")
}
