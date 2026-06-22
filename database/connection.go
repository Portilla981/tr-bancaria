package database

import (
	"fmt" // Formato

	"os" // Variable para llamar métodos del sistema o las variables del entorno

	"tr-bancaria/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {

	// *Se utiliza principalmente trabajando en desarrollo para pruebas de la api
	//dsn := "host=localhost user=admin password=admin dbname=prueba port=5432 sslmode=disable" // información de conexión

	// *host=db es el nombre del host interno de red Docker para la creación de imagen y el empaquetamiento definitivo de la api
	//dsn := "host=db user=admin password=admin dbname=prueba port=5432 sslmode=disable" // información de conexión ya directamente con la db

	// *Este fragmento es para usar las variables de entorno, llamara a las variables del archivo .env
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// Construcción de la ruta para reemplazo de los valores según lo almacenado
	dsn := fmt.Sprintf( // Sintaxis para formar un string
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		// Valores q se llamara a remplazar por orden de la cadena
		host,
		user,
		password,
		dbname,
		port,
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil { // Captura de errores cuando sea nulo o vació

		panic("Error conectando a la base de datos")

	}

	// Mensaje json cuando se haga la conexión efectivamente
	fmt.Println("Base de datos conectada correctamente")

	DB = database

	// AUTO MIGRATION (esto crea tablas automáticamente)
	DB.AutoMigrate(&models.Transaction{})
	DB.AutoMigrate(&models.Account{})

}
