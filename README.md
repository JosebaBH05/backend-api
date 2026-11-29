# Backend API (Go + Gin + MySQL)

API REST desarrollada en **Go** con el framework **Gin** y **MySQL 8.4**, estructurada bajo una arquitectura por capas (**Controller – Repository – Model**), contenedorizada con **Docker** y **Docker Compose**, e incorporando limitación de peticiones por IP (*rate limiting*) para mitigar ráfagas y abusos de denegación de servicio (DoS).

---

## Descripción y funcionalidades

El servicio expone un CRUD completo sobre la entidad `User` conectado a una base de datos relacional MySQL:

* `GET /users` — Obtiene el listado completo de usuarios.
* `GET /users/:id` — Consulta un usuario por su ID (`200 OK`, `400 Bad Request` si el ID no es numérico o `404 Not Found` si no existe).
* `POST /users` — Crea un usuario validando el cuerpo JSON (`201 Created` o `400 Bad Request`).
* `PUT /users/:id` — Actualiza un usuario existente (`200 OK`, `400 Bad Request` o `404 Not Found`).
* `DELETE /users/:id` — Elimina un usuario por su ID (`200 OK` o `404 Not Found`).

---

## Arquitectura del proyecto

El código está dividido en paquetes con responsabilidades separadas para facilitar su mantenimiento, escalabilidad y revisión:

```text
backend-api/
├── config/
│   └── database.go        # Conexión a MySQL mediante variables de entorno y reintentos
├── controllers/
│   └── user_controller.go # Gestión HTTP, validación de entradas y códigos de estado
├── docs/                  # Documentación adicional del proyecto
├── middlewares/
│   └── rate_limit.go      # Rate limiting por IP con golang.org/x/time/rate (429)
├── models/
│   └── user.go            # Modelo User y reglas de validación (binding)
├── repositories/
│   └── user_repository.go # Consultas SQL y acceso a datos en MySQL
├── routes/
│   └── user_routes.go     # Definición de rutas y conexión con controladores
├── Dockerfile             # Multi-stage build (compilación en Go + ejecución en Alpine)
├── docker-compose.yml     # Orquestación de MySQL 8.4 y la API
├── go.mod
├── go.sum
└── main.go                # Arranque de dependencias, middleware, rutas y servidor HTTP
