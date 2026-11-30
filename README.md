# Backend API - CRUD de Usuarios (Go + Gin + MySQL)

Proyecto de API REST desarrollada en **Go** usando el framework **Gin** y **MySQL 8.4**. El código está organizado por capas (**Controller – Repository – Model**), contenedorizado con **Docker Compose** y cuenta con un middleware de *rate limiting* por IP para evitar saturaciones o abusos de peticiones.

---

## ¿Qué hace esta API?

Permite gestionar usuarios mediante operaciones CRUD básicas conectadas a una base de datos MySQL:

* `GET /users` — Devuelve la lista de todos los usuarios.
* `GET /users/:id` — Busca un usuario por su ID (`200` si existe, `400` si el ID no es válido, `404` si no se encuentra).
* `POST /users` — Crea un nuevo usuario a partir de un JSON (`201 Created`).
* `PUT /users/:id` — Actualiza los datos de un usuario existente (`200 OK`).
* `DELETE /users/:id` — Elimina un usuario por su ID (`200 OK`).

---



## Estructura del proyecto

He separado el proyecto en carpetas según la responsabilidad de cada parte:

```text
backend-api/
├── config/
│   └── database.go        # Conexión a MySQL y reintentos al arrancar
├── controllers/
│   └── user_controller.go # Lógica de las peticiones HTTP y respuestas
├── middlewares/
│   └── rate_limit.go      # Middleware de rate limiting por IP (429 Too Many Requests)
├── models/
│   └── user.go            # Estructura del modelo User y validaciones
├── repositories/
│   └── user_repository.go # Consultas SQL contra MySQL
├── routes/
│   └── user_routes.go     # Definición de los endpoints
├── Dockerfile             # Construcción de la imagen de la API
├── docker-compose.yml     # Levantamiento conjunto de MySQL y la API
├── go.mod
├── go.sum
└── main.go                # Punto de entrada de la aplicación
```
## Cómo ejecutar el proyecto

Solo hace falta tener Docker instalado. Desde la carpeta raíz del proyecto, ejecuta:
docker compose up --build

Esto levanta dos contenedores:

  - MySQL (mysql:8.4): con healthcheck para esperar a que la base de datos esté lista antes de arrancar la API y un volumen para conservar los datos.

  - API en Go: disponible en http://localhost:8080.

## Tabla necesaria en MySQL 
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    surname VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE
);

## Variables de entorno
Se pueden configurar las credenciales y conexión mediante variables de entorno (en docker-compose.yml ya vienen configuradas por defecto):
| Variable | Por defecto (local) | En Docker Compose | Descripción |
| :--- | :--- | :--- | :--- |
| `DB_HOST` | `localhost` | `mysql` | Dirección del servidor MySQL |
| `DB_PORT` | `3307` | `3306` | Puerto de MySQL |
| `DB_USER` | `root` | `root` | Usuario de la base de datos |
| `DB_PASSWORD` | `root` | `root` | Contraseña |
| `DB_NAME` | `backend_db` | `backend_db` | Nombre de la base de datos |
| `GIN_MODE` | `debug` | `release` | Modo de ejecución de Gin |

## Ejemplos para probar los endpoints

Crear un usuario:
POST http://localhost:8080/users \
  "Content-Type: application/json" \
  '{"name":"Ana","surname":"Garcia","email":"ana.garcia@example.com"}'
  
Listar usuarios o ver uno en concreto:
http://localhost:8080/users
http://localhost:8080/users/id


Actualizar un usuario:
PUT http://localhost:8080/users/1 \
  "Content-Type: application/json" \
  '{"name":"Ana","surname":"Garcia Ruiz","email":"ana.ruiz@example.com"}'


Eliminar un usuario:
DELETE http://localhost:8080/users/1
