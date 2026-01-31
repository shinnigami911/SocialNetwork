# SocialNetwork

A full-stack social media application built with a Go backend and a Svelte frontend.

## Prerequisites

Before running the project, ensure you have the following installed:

- **Go** (v1.22 or higher)
- **Node.js** (v18 or higher)
- **PostgreSQL**
- **Redis**
- **Migrate CLI** (optional, for running migrations via Makefile)

## Backend Setup

The backend is built with Go, using Chi router, PostgreSQL for data, and Redis for caching.

1.  **Clone the repository**
    ```bash
    git clone https://github.com/shinnigami911/SocialNetwork.git
    cd SocialNetwork
    ```

2.  **Environment Variables**
    Review the `.envrc` file or create a `.env` file with the following variables:
    ```bash
    ADDR=":3000"
    DB_ADDR="postgres://user:password@localhost/dbname?sslmode=disable"
    ENV="dev"
    EXTERNAL_URL="localhost:3000"
    # Mailer keys (SendGrid/MailTrap)
    ```

3.  **Run Database Migrations**
    If you have the `migrate` CLI installed (or use the Makefile):
    ```bash
    make migrate-up
    ```

4.  **Seed the Database (Optional)**
    Populate the database with dummy data:
    ```bash
    make seed
    ```

5.  **Run the Server**
    ```bash
    go run cmd/api/main.go
    ```
    The server will start on `http://localhost:3000` (or the port defined in `ADDR`).

## Frontend Setup

The frontend is a single-page application built with **Svelte** and **Vite**, located in the `web/` directory.

1.  **Navigate to the web directory**
    ```bash
    cd web
    ```

2.  **Install Dependencies**
    ```bash
    npm install
    ```

3.  **Run Development Server**
    ```bash
    npm run dev
    ```
    The application will typically be accessible at `http://localhost:5173`.

## API Documentation (Swagger)

The project includes auto-generated Swagger documentation for the API.

1.  **Generate Documentation**
    If you have changed API definitions, regenerate the docs:
    ```bash
    make gen-docs
    ```

2.  **Access Swagger UI**
    Start the backend server and visit:
    ```
    http://localhost:3000/v1/swagger/index.html
    ```

## Makefile Commands

- `make test`: Run Go tests.
- `make migration <name>`: Create a new migration file.
- `make migrate-up`: Apply up migrations.
- `make migrate-down`: Rollback migrations.
- `make seed`: Run the database seeder.
- `make gen-docs`: Generate Swagger documentation using `swag`.
