# polyglot-sms-service

A small polyglot microservices system for sending and storing SMS messages. It pairs a **Java / Spring Boot** service that accepts and dispatches send requests with a **Go** service that consumes and persists delivery events, connected asynchronously through **Kafka**.

> The "polyglot" in the name refers to the two services being written in different languages (Java and Go) while communicating over the same event contract — a common pattern for demonstrating cross-language microservice design.

## Architecture

```mermaid
flowchart LR
    Client -->|POST /v1/sms/send| Sender[sms-sender<br/>Java · Spring Boot]
    Sender -->|check blocklist| Redis[(Redis)]
    Sender -->|publish SmsEvent| Kafka[(Kafka<br/>topic: sms-events)]
    Kafka -->|consume| Store[sms-store<br/>Go]
    Store -->|persist| Mongo[(MongoDB<br/>sms_db)]
    Client -->|GET /v1/user/:id/messages| Store
```

| Service | Language | Role |
|---|---|---|
| `sms-sender` | Java 17 / Spring Boot 3.2 | Accepts send requests, checks Redis for blocked numbers, mocks a vendor call, publishes an `SmsEvent` to Kafka |
| `sms-store` | Go 1.24 | Consumes `SmsEvent`s from Kafka, persists them to MongoDB, exposes an API to look up a user's message history |

## Features

- REST endpoint to send an SMS with basic phone-number/message validation
- Redis-backed blocklist check before a message is sent
- Asynchronous event flow via Kafka so the send path and the storage path scale independently
- Durable message history in MongoDB, indexed by `user_id` + `timestamp`
- Health check endpoint on the storage service
- Unit tests for the sender's core service logic (JUnit 5 + Mockito)

## Tech stack

- **Languages:** Java 17, Go 1.24
- **Frameworks/libraries:** Spring Boot 3.2 (Web, Kafka, Data Redis, Validation), Lombok, IBM Sarama (Kafka client for Go), MongoDB Go Driver
- **Infrastructure:** Apache Kafka + ZooKeeper (Confluent images), Redis 7, MongoDB 7, Docker Compose

## API Reference

### `sms-sender` (default port `8080`)

| Method | Path | Description |
|---|---|---|
| `POST` | `/v1/sms/send` | Send an SMS. Body: `{ "phoneNumber": string, "message": string, "userId": string }`. Returns `200` with status `SUCCESS`/`FAIL`, `403` if the number is blocked, `500` on failure to publish the event. |

### `sms-store` (default port `8081`)

| Method | Path | Description |
|---|---|---|
| `GET` | `/v1/user/{userId}/messages` | Returns the stored message history for a user, most recent first. |
| `GET` | `/health` | Liveness check. |

## Getting started

### Prerequisites

- Docker and Docker Compose
- JDK 17+ and Maven (for `sms-sender`)
- Go 1.24+ (for `sms-store`)

### 1. Start the infrastructure

```bash
docker-compose up -d
```

This brings up ZooKeeper, Kafka, Redis, and MongoDB as defined in `docker-compose.yml`.

### 2. Run `sms-sender`

```bash
cd sms-sender
./mvnw spring-boot:run
```

Runs on `http://localhost:8080`. Configuration lives in `src/main/resources/application.yml` (Kafka bootstrap servers, Redis host/port, Kafka topic name).

### 3. Run `sms-store`

```bash
cd sms-store
go run ./cmd
```

Runs on `http://localhost:8081` by default. Configured entirely through environment variables (see below), each with a sensible local default.

| Variable | Default | Description |
|---|---|---|
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `KAFKA_BROKERS` | `localhost:9092` | Kafka broker address |
| `KAFKA_TOPIC` | `sms-events` | Topic consumed for SMS events |
| `KAFKA_GROUP` | `sms-store-group` | Kafka consumer group ID |
| `PORT` | `8081` | HTTP port for the store service |

### 4. Try it out

```bash
curl -X POST http://localhost:8080/v1/sms/send \
  -H "Content-Type: application/json" \
  -d '{"phoneNumber": "+15551234567", "message": "hello", "userId": "user123"}'

curl http://localhost:8081/v1/user/user123/messages
```

## Project structure

```
polyglot-sms-service/
├── docker-compose.yml        # Kafka, ZooKeeper, Redis, MongoDB
├── sms-sender/                # Java / Spring Boot
│   ├── pom.xml
│   └── src/main/java/com/sms/sender/
│       ├── controller/        # REST endpoint
│       ├── service/           # Send logic, blocklist check, vendor call (mocked)
│       ├── dto/                # Request/response/event models
│       ├── exception/         # Custom exceptions
│       └── config/            # Kafka producer + Redis config
└── sms-store/                  # Go
    ├── cmd/main.go             # Entrypoint: Mongo connect, Kafka consumer, HTTP server
    └── internal/
        ├── consumer/           # Kafka consumer group
        ├── handler/            # HTTP handlers
        ├── service/            # Business logic
        ├── repository/         # MongoDB access
        └── model/              # SmsMessage model
```

## Testing

```bash
cd sms-sender
./mvnw test
```

Covers the success path and the blocked-user path for `SmsServiceImpl`.

## Notes and known limitations

- The third-party SMS vendor call in `sms-sender` is currently **mocked** — it simulates ~100ms of latency and randomly returns `SUCCESS` (80%) or `FAIL` (20%) rather than calling a real provider. A vendor API URL is present in configuration but not yet wired up.
- No authentication/authorization is implemented on either service.
- No license file is currently included in this repository.

## License

No license has been specified for this project yet.
