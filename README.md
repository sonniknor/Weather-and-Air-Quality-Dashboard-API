# Assignment 2 | PROG2005 - Weather & Air Quality Dashboard API

This project is a RESTful service written in Go that aggregates live data from multiple external
APIs to provide users with configurable environmental and air quality dashboards. The service
manages dashboard configurations, persists state using Firebase Firestore, and utilizes a
webhook-based notification system for lifecycle events and data threshold alerts.

## 🚀 Setup and Installation

### Prerequisites
* **Go 1.22+**: Required for native routing support (`http.ServeMux`).
* **Firebase Project**: A `service-account.json` file is required for Firestore access.
* **Docker**: For containerized deployment to OpenStack SkyHigh.

### Environment Variables
The application is configured via environment variables:
* `PORT`: The port the server listens on (default: `8080`).
* `FIREBASE_CREDENTIALS`: JSON content of the service account (for cloud deployment). If omitted,
* the service looks for a local `service-account.json` file.
* `OPENAQ_API_KEY`: API key for OpenAQ v3 (recommended to avoid 429 errors).

### How to Run Locally
1. Place your firebase credential file in the project root.
2. Run the application:

   `go run cmd/server/main.go`

---

## 📁 Project Structure
The code is structured to separate concerns between API logic, data fetching, and database management:
* `cmd/server/`: Contains `main.go`, the application entry point and router setup.
* `internal/api/`: Handlers for all REST endpoints (controllers).
* `internal/fetcher/`: Logic for fetching and aggregating data from external APIs (Orchestrator).
* `internal/database/`: Firebase Firestore initialization and helper functions.
* `internal/models/`: Go structs for JSON parsing and database documents.
* `internal/webhooks/`: Logic for filtering and dispatching asynchronous notifications.

---

## 📡 API Endpoints

| Method | Endpoint | Description | Expected Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/assignment-2/v1/registrations/` | Register a new dashboard configuration. | 201, 400 |
| `GET` | `/assignment-2/v1/registrations/{id}` | Retrieve a specific configuration. | 200, 404 |
| `GET` | `/assignment-2/v1/registrations/` | Retrieve all stored configurations. | 200 |
| `PUT` | `/assignment-2/v1/registrations/{id}` | Replace a specific configuration. | 200, 404 |
| `DELETE` | `/assignment-2/v1/registrations/{id}`| Delete a configuration. | 204, 404 |
| `GET` | `/assignment-2/v1/dashboards/{id}` | Retrieve a populated dashboard (uses cache). | 200, 404 |
| `POST` | `/assignment-2/v1/notifications/` | Register a new webhook registration. | 201, 400 |
| `GET` | `/assignment-2/v1/notifications/{id}` | Retrieve a specific webhook. | 200, 404 |
| `GET` | `/assignment-2/v1/notifications/` | List all registered webhooks. | 200 |
| `DELETE` | `/assignment-2/v1/notifications/{id}` | Delete a webhook registration. | 204, 404 |
| `GET` | `/assignment-2/v1/status/` | Returns health overview of dependencies. | 200, 500 |

---

## 🛠 Technical Design Choices

### 1. Parallel Data Fetching (Goroutines)
To optimize response times for the `/dashboards/` endpoint, we utilize Go routines and `sync.WaitGroup` in the
orchestrator. Data from Open-Meteo, OpenAQ, and the Currency API are fetched concurrently. This reduces total
latency from the sum of all requests to the latency of the slowest provider.

### 2. Caching (Cache-Aside Pattern)
We use Firebase to cache responses from upstream APIs to minimize repeated outbound calls.
* **Mechanism**: The system checks the `dashboards` collection first. If a recently fetched dashboard exists
* (under 60 minutes old), it is returned immediately.
* **Rationale**: Upstream data like weather forecasts and air quality do not change minute-by-minute, making
* an hourly cache sufficient while protecting against API rate-limiting.

### 3. OpenAQ v3 Integration & Compromise
Due to the deprecation of OpenAQ v2, we have used **OpenAQ v3**.
* **Radius Compromise**: OpenAQ v3 limits point searches to a 25 km radius. While the assignment requested 50 km,
* we have capped it at 25 km to comply with official v3 API constraints and ensure reliability.
* **Two-Step Process**: To prevent "null" readings from defective or irrelevant sensors (e.g., ozone-only stations),
* the code first searches for valid locations (`/locations`), filters for those with PM2.5/PM10 sensors, and then
* fetches measurements from that specific station (`/sensors`).

### 4. Asynchronous Webhooks
Webhooks are dispatched in background goroutines after a dashboard is generated. This ensures immediate
responses to the client without waiting for third-party webhook receivers to resolve. We optimize database
lookups by using Firestore's `.Where()` filtering to retrieve only relevant notifications for a specific
country, reducing memory overhead.

### 5. Minimal External Dependencies
Per the assignment guidelines, this project strictly utilizes Go's standard library for routing
(via Go 1.22+ `http.ServeMux`) and general logic. The only external dependency introduced is the
official Firebase/Firestore SDK, fulfilling the requirement for persistent state management.
No other third-party web frameworks were used, keeping the application lightweight and idiomatic.

---

## 🐳 Docker
The service is fully containerized for deployment.

    # Build the container image
    docker build -t envdash .

    # Run the container locally (injecting environment variables)
    docker run -p 8080:8080 -e PORT=8080 -e OPENAQ_API_KEY="private_key" -e FIREBASE_CREDENTIALS="$(cat firebase_credential_file)" envdash-server

---

## ⚠️ Known Issues and Limitations
* **OpenAQ Rate Limits**: Without an API key, OpenAQ v3 may return `HTTP 429 Too Many Requests`.
* We handle this via partial failure handling by returning an "unknown" status for air quality 
* rather than crashing the request.
* **Hardcoded Upstream IPs**: Per assignment requirements, RestCountries and Currency APIs are
* hardcoded to `129.241.150.113`. Outages at these IPs will directly affect dashboard availability.
* **Webhook Threshold Edge Case**: If a user registers a `THRESHOLD` webhook for a field (e.g., `pm25`)
* that is disabled (`false`) in the corresponding dashboard configuration, the registration is accepted
* by the API. However, the webhook will never fire, as the data is not fetched or evaluated during
* dashboard generation.

---

## 👥 Group Organization and Contributions
Most work was done together!
* **Sønnik**: Architecture, Fetcher logic, Docker, Testing, notofication/status handlers.
* **Maxymilian**: Firebase integration, caching, CRUD handlers, OpenAQ v3-API, webhooks.
