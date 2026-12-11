# Package Decisions
This document explains why the project uses each package that is not part of the Go standard library.

## `github.com/joho/godotenv`
- **What it does:** It reads the `.env` file and adds each variable to the process environment. After that, `os.Getenv` can read them.
- **Why we use it:** The standard library cannot read a `.env` file. With this package, we keep local settings in one file and do not export them by hand in each shell.
- **Where:** `config.go`. If the `.env` file does not exist, the app continues and uses the variables that the environment already has. This lets the app run in a container or in CI without a `.env` file.

## `gorm.io/gorm` and `gorm.io/driver/postgres`
- **What it does:** GORM is an ORM (Object Relational Mapper). It maps Go structs to database tables and writes the SQL for us. The `postgres` driver connects GORM to PostgreSQL.
- **Why we use it:** Our queries are simple create, read, update and delete operations. With GORM, we do not write SQL or scan rows into structs by hand.
- **Where:** `db.go` opens the connection. `user/postgres_user_store.go` and `product/postgres_product_store.go` run the queries.
