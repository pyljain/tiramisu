# Tiramisu

A lightweight URL filtering proxy server for controlling agent access to specific domains.

## Overview

Tiramisu is a Go-based HTTP/HTTPS proxy that acts as a security layer between agents and the internet. It authenticates agents and enforces domain-based access control policies, ensuring that each agent can only reach approved domains and paths.

## Features

- **Agent-based Authentication**: Uses HTTP Basic Authentication to identify agents
- **Domain Whitelisting**: Each agent has a configurable list of allowed domains
- **Prefix-based Path Matching**: Flexible URL filtering using domain and path prefixes
- **HTTP & HTTPS Support**: Handles both standard HTTP proxying and HTTPS CONNECT tunneling
- **YAML Configuration**: Simple, declarative configuration format
- **Lightweight**: Minimal dependencies, ~220 lines of core code

## Architecture

```
┌─────────────┐
│   Agent     │
└──────┬──────┘
       │ Request with Proxy-Authorization header
       ▼
┌─────────────────────────────────────────┐
│         Tiramisu Proxy Server           │
│  ┌─────────────────────────────────┐   │
│  │  1. Authenticate Agent          │   │
│  │  2. Validate Domain/Path        │   │
│  │  3. Route Request               │   │
│  └─────────────────────────────────┘   │
└──────┬──────────────────────────────────┘
       │
       ├─ ALLOWED → Forward to Target
       │            ┌─────────────────┐
       │            │  Target Server  │
       │            └─────────────────┘
       │
       └─ DENIED → Return 401 Unauthorized
```

## Request Flow Sequence Diagram

```
┌──────┐                 ┌──────────┐                ┌────────────┐
│Client│                 │ Tiramisu │                │   Target   │
│Agent │                 │  Proxy   │                │   Server   │
└───┬──┘                 └────┬─────┘                └─────┬──────┘
    │                         │                            │
    │ GET http://target/path  │                            │
    │ Proxy-Authorization:    │                            │
    │ Basic base64(agent:pwd) │                            │
    ├────────────────────────>│                            │
    │                         │                            │
    │                    ┌────▼─────┐                      │
    │                    │ Extract  │                      │
    │                    │ Agent    │                      │
    │                    │ Name     │                      │
    │                    └────┬─────┘                      │
    │                         │                            │
    │                    ┌────▼─────┐                      │
    │                    │ Lookup   │                      │
    │                    │ Agent in │                      │
    │                    │ Config   │                      │
    │                    └────┬─────┘                      │
    │                         │                            │
    │                    ┌────▼─────────┐                  │
    │                    │ Check Domain │                  │
    │                    │ Against      │                  │
    │                    │ AllowedList  │                  │
    │                    └────┬─────────┘                  │
    │                         │                            │
    │              ┌──────────┴────────────┐               │
    │              │                       │               │
    │         ┌────▼─────┐           ┌────▼─────┐         │
    │         │ ALLOWED  │           │ DENIED   │         │
    │         └────┬─────┘           └────┬─────┘         │
    │              │                      │               │
    │              │                      │ 401           │
    │              │                      │ Unauthorized  │
    │              │                      │<──────────────┤
    │              │                                      │
    │      ┌───────▼────────┐                             │
    │      │ Route Request  │                             │
    │      │  - HTTP        │                             │
    │      │  - CONNECT     │                             │
    │      └───────┬────────┘                             │
    │              │                                      │
    │              │ Forward Request                      │
    │              ├─────────────────────────────────────>│
    │              │                                      │
    │              │                    Process Request   │
    │              │                    ┌────────────────┐│
    │              │                    │                ││
    │              │                    └────────────────┘│
    │              │                                      │
    │              │            Response                  │
    │              │<─────────────────────────────────────┤
    │              │                                      │
    │   Response   │                                      │
    │<─────────────┤                                      │
    │              │                                      │
```

## Installation

### Prerequisites

- Go 1.x or higher

### Build

```bash
go build -o tiramisu
```

## Configuration

Create a YAML configuration file (e.g., `config.yaml`):

```yaml
version: v1
kind: agentPolicies
spec:
  port: 8080
  agents:
  - name: cbdc-agent
    allowedDomains:
    - google.com
    - docs.lakera.ai
  - name: fomc-agent
    allowedDomains:
    - www.federalreserve.gov
```

### Configuration Schema

| Field | Type | Description |
|-------|------|-------------|
| `version` | string | Configuration version (e.g., "v1") |
| `kind` | string | Resource type (e.g., "agentPolicies") |
| `spec.port` | int | Port number for the proxy server |
| `spec.agents` | array | List of agent configurations |
| `spec.agents[].name` | string | Agent identifier used in authentication |
| `spec.agents[].allowedDomains` | array | List of allowed domains/paths (prefix matching) |

## Usage

### Starting the Server

```bash
./tiramisu config.yaml
```

The server will start on the configured port (default: 8080).

### Making Requests Through the Proxy

#### Using curl

```bash
# HTTP request
curl -x http://127.0.0.1:8080 \
     -U cbdc-agent:password \
     http://google.com/search?q=example

# HTTPS request
curl -x http://127.0.0.1:8080 \
     -U cbdc-agent:password \
     https://docs.lakera.ai/docs
```

#### Using HTTP Client Libraries

Set the proxy URL and include the `Proxy-Authorization` header:

```
Proxy-Authorization: Basic base64(agent-name:password)
```

Example (Python):

```python
import requests
import base64

proxy = "http://127.0.0.1:8080"
agent_creds = "cbdc-agent:password"
encoded_creds = base64.b64encode(agent_creds.encode()).decode()

headers = {
    "Proxy-Authorization": f"Basic {encoded_creds}"
}

proxies = {
    "http": proxy,
    "https": proxy
}

response = requests.get(
    "http://google.com/search",
    headers=headers,
    proxies=proxies
)
```

## How It Works

### 1. Authentication

- Client sends requests with a `Proxy-Authorization` header containing Base64-encoded credentials
- Format: `agent-name:password`
- Tiramisu extracts the agent name and validates it against the configuration

### 2. Domain Validation

- The proxy checks if the requested domain and path match any entry in the agent's `allowedDomains` list
- Uses **prefix matching**: `hostname + path` must start with an allowed domain/path
- Example: If `docs.lakera.ai` is allowed, then `docs.lakera.ai/api/search` is also allowed

### 3. Request Routing

#### HTTP Requests
- Uses Go's `httputil.ReverseProxy` to forward requests to the target server

#### HTTPS Requests (CONNECT Method)
- Establishes a TCP tunnel between client and server
- Hijacks the HTTP connection for bidirectional data transfer
- Enables transparent HTTPS proxying without decrypting traffic

### 4. Response

- **Allowed requests**: Proxied response from target server
- **Denied requests**: 401 Unauthorized status code

## Project Structure

```
tiramisu/
├── main.go              # Entry point, server initialization
├── pkg/
│   ├── config/
│   │   └── config.go    # Configuration loading and parsing
│   └── server/
│       └── server.go    # Proxy server logic, authentication, routing
├── samples/
│   └── config.yaml      # Sample configuration file
├── go.mod               # Go module definition
└── go.sum               # Go dependency checksums
```

## Security Considerations

- **Authentication**: The current implementation uses Basic Authentication over HTTP. Consider using HTTPS for the proxy connection in production environments.
- **Password Storage**: Passwords are handled client-side. The server only validates agent names.
- **Access Control**: Domain whitelisting prevents agents from accessing unauthorized resources.
- **Logging**: Request details (agent name, host, path) are logged for auditing purposes.

## Use Cases

- **AI Agent Control**: Restrict what external resources AI agents can access
- **Development Environment**: Control outbound access for development tools
- **Security Testing**: Create sandboxed environments with limited internet access
- **Compliance**: Enforce organizational policies on allowed domains
- **Multi-tenant Systems**: Provide isolated internet access per tenant/agent

## Error Responses

| Status Code | Reason |
|-------------|--------|
| 401 Unauthorized | Missing `Proxy-Authorization` header |
| 401 Unauthorized | Invalid or unknown agent name |
| 401 Unauthorized | Requested domain not in allowed list |
| 500 Internal Server Error | Proxy or connection errors |

## Dependencies

- `gopkg.in/yaml.v3` - YAML parsing for configuration files
- Go standard library - HTTP server, reverse proxy, networking

## License

[Add your license information here]

## Contributing

[Add contribution guidelines here]

## Support

[Add support/contact information here]
