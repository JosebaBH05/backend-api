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
