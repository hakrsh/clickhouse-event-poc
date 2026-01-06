# ClickHouse Kafka Event Capture POC

This project is a **proof of concept** for capturing real-time events using **Kafka**, ingesting them via a **Go consumer**, and storing them in **ClickHouse** for analytics.

---

## 🏗 Architecture

```
Go Event Generator
        ↓
     Kafka (events topic)
        ↓
Go Consumer (batching)
        ↓
   ClickHouse (MergeTree)
```

---

## 📁 Project Structure

```
clickhouse-event-poc/
├── cmd/
│   ├── producer/          # Kafka event generator
│   │   └── main.go
│   └── consumer/          # Kafka → ClickHouse consumer
│       └── main.go
├── internal/
│   ├── event/             # Shared event model
│   ├── generator/         # Event simulation logic
│   └── clickhouse/        # Batched ClickHouse writer
├── scripts/
│   └── schema.sql         # ClickHouse DDL
├── docker-compose.yml
├── go.mod
└── README.md
```

---

## ✅ Prerequisites

* Docker + Docker Compose
* Go ≥ 1.20

---

## 🚀 Setup & Run Instructions

### 1️⃣ Start Kafka & ClickHouse

```bash
docker compose up -d
```

Verify containers:

```bash
docker ps
```

---

### 2️⃣ Create Kafka topic

Kafka **does not guarantee auto topic creation**, so create it explicitly:

```bash
docker exec -it $(docker ps -qf name=kafka) \
kafka-topics --bootstrap-server localhost:9092 \
--create \
--topic events \
--partitions 3 \
--replication-factor 1
```

Verify:

```bash
docker exec -it $(docker ps -qf name=kafka) \
kafka-topics --bootstrap-server localhost:9092 --list
```

---

### 3️⃣ Create ClickHouse schema

Connect to ClickHouse:

```bash
docker exec -it $(docker ps -qf name=clickhouse) clickhouse-client
```

Run:

```sql
CREATE DATABASE IF NOT EXISTS analytics;

CREATE TABLE analytics.events
(
    event_time  DateTime64(3),
    event_date  Date MATERIALIZED toDate(event_time),
    event_name  LowCardinality(String),
    user_id     UInt64,
    session_id  String,
    properties  Map(String, String)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_date)
ORDER BY (event_time, event_name, user_id);
```

Verify:

```sql
SHOW TABLES FROM analytics;
```

---

### 4️⃣ Install Go dependencies

```bash
go mod tidy
```

---

### 5️⃣ Run the producer (event generator)

```bash
go run cmd/producer/main.go
```

This simulates real-world user events and writes them to Kafka.

---

### 6️⃣ Run the consumer (Kafka → ClickHouse)

In another terminal:

```bash
go run cmd/consumer/main.go
```

---

## 🔍 Verify data in ClickHouse

```sql
SELECT count(*) FROM analytics.events;
```

```sql
SELECT event_name, count()
FROM analytics.events
GROUP BY event_name;
```