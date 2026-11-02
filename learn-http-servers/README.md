# All the practice code in the Learn HTTP Servers course

Note: This project doesn't use any form of AI/LLM assistance.

## Prerequisite

### Go 1.27.0 or above

This is a Go project, you should have Go installed already. Make sure the minium version is 1.27.0 as declared in [`go.mod`](./go.mod).

Either using your OS package manager, some devtool version managers like ASDF, or following [the official instructions](https://go.dev/doc/install).

### CLIs

You need these CLIs installed:

- [`goose`](https://github.com/joho/godotenv)
- [`godotenv`](https://github.com/joho/godotenv)

In [`Makefile`](./Makefile), godotenv is used to load enviroment variables from `.env`. Without it, string concat in some variables is not possible.

[sqlc](https://github.com/sqlc-dev/sqlc) if you want to contribute new SQL schema.
[golangci-lint](https://golangci-lint.run/) is nice but not a must-have.

### Env files

Create two env files from [`.env.example`](./.env.example) name `.env` and `.env.prod`.
The `.env` file is used for development, `.env.prod` is used for Docker.

You should not change the default values in [`.env.example`](./.env.example).

### Database migration

You will need [Goose](https://github.com/pressly/goose) to migration the database. Hope I don't need to show you how to install a 🪿

The way you want to run `goose` command depends on you. In my case, I use [`godotenv`](https://github.com/joho/godotenv) to load the enviroment variables from `.env` to shell and then run the following command:

```sh
make db-migrate-up
```

## Usage

Assume you already have a `.env.prod` file ready. Run the following command:

```sh
docker compose --env-file .env.prod up -d
```
