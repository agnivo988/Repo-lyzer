# Repo-lyzer

<p align="center">
  <img src="https://res.cloudinary.com/dhyii4oiw/image/upload/v1767324445/Screenshot_2026-01-02_085503_ros5gz.png" alt="Repo-lyzer Logo" width="300">
</p>

**Repo-lyzer** is a modern, terminal-based CLI tool written in **Golang** that analyzes GitHub repositories and presents useful repository insights through an interactive dashboard.

---

## 📖 About the Project

Repo-lyzer helps developers understand the structure, activity, and overall health of a GitHub repository.

It collects repository information and presents it in a simple terminal interface with analytics, visual summaries, repository exploration, and export options.

The application is designed to make repository analysis faster and easier directly from the command line.

---

## ✨ Features

- **Deep Analytics** – Analyze repository health, maturity, activity, and other metrics.
- **Contribution Analysis** – Evaluate repository contribution-related metrics using the `--contribute` option.
- **Interactive TUI** – Navigate repository information using a keyboard-driven terminal interface.
- **Visual Data** – View language distributions, commit activity, and other repository statistics.
- **File Explorer** – Explore repository structures directly inside the dashboard.
- **Multi-Format Export** – Export analysis results in JSON, Markdown, CSV, or HTML formats.
- **GitHub Integration** – Fetch repository information directly through the GitHub API.
- **Scheduled Analysis** – Support for automated or repeated repository analysis through daemon mode.

---

## 🚀 Quick Start

### Prerequisites

Before using Repo-lyzer, make sure you have:

- **Go 1.21+**
- **Docker** (optional)
- A **GitHub Personal Access Token** for GitHub API access

---

## 📦 Installation

Install Repo-lyzer using Go:

```bash
go install github.com/agnivo988/Repo-lyzer@latest
```

Verify the installation:

```bash
repo-lyzer version
```

---

## ▶️ Basic Usage

### Quick Repository Summary

Get a short summary of a repository:

```bash
repo-lyzer summary golang/go
```

### Full Repository Analysis

Run an interactive analysis:

```bash
repo-lyzer analyze microsoft/vscode
```

### Contribution Analysis

Run repository analysis with contribution-related metrics:

```bash
repo-lyzer analyze microsoft/vscode --contribute
```

---

## 🐳 Docker Usage

Repo-lyzer can also be run using Docker without installing Go locally.

### Build the Docker Image

```bash
docker build -t repo-lyzer .
```

### Run Repo-lyzer

```bash
docker run -it --rm repo-lyzer
```

---

## ⚙️ Docker Compose

For daemon-based execution and scheduled analysis:

```bash
docker compose up -d
```

View logs:

```bash
docker compose logs -f
```

Stop the service:

```bash
docker compose down
```

---

## 🔐 Environment Variables

Repo-lyzer can be configured using environment variables.

| Variable | Description |
|---|---|
| `REPO_LYZER_GITHUB_TOKEN` | GitHub Personal Access Token |
| `REPO_LYZER_INTERVAL` | Scheduler interval such as `30s`, `5m`, or `1h` |
| `REPO_LYZER_LOG_LEVEL` | Logging level: `debug`, `info`, `warn`, or `error` |
| `REPO_LYZER_CONFIG_PATH` | Custom configuration file path |

Example:

```bash
export REPO_LYZER_GITHUB_TOKEN="your-github-token"
```

For Docker Compose, configuration and generated reports can be stored through the local `./data` directory.

---

## 🏗️ Architecture Overview

```text
┌────────────────────────────────────────────┐
│                 main.go                    │
└────────────────────────────────────────────┘
                     │
                     ▼
┌────────────────────────────────────────────┐
│                  cmd/                      │
└────────────────────────────────────────────┘
                     │
                     ▼
┌────────────────────────────────────────────┐
│               internal/ui/                 │
└────────────────────────────────────────────┘
          │              │              │
          ▼              ▼              ▼
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│    github    │  │   analyzer   │  │    output    │
└──────────────┘  └──────────────┘  └──────────────┘
```

### Main Components

**GitHub Layer**  
Communicates with GitHub APIs and retrieves repository information.

**Analyzer Layer**  
Processes repository data and calculates the required metrics.

**UI Layer**  
Displays repository insights through the terminal-based interface.

**Output Layer**  
Generates reports in supported formats such as JSON, Markdown, CSV, and HTML.

---

## 📁 Project Structure

```text
Repo-lyzer/
│
├── cmd/
├── internal/
│   ├── ui/
│   ├── github/
│   ├── analyzer/
│   └── output/
│
├── docs/
├── data/
├── main.go
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## 🧪 Development Setup

Download project dependencies:

```bash
go mod download
```

Run tests:

```bash
go test ./...
```

Build the application:

```bash
go build -o repo-lyzer .
```

Run formatting:

```bash
go fmt ./...
```

---

## 📚 Documentation

Detailed project documentation is available in the `docs/` directory.

### Architecture

[ARCHITECTURE.md](docs/ARCHITECTURE.md)

### Analyzer Integration

[ANALYZER_INTEGRATION.md](docs/ANALYZER_INTEGRATION.md)

### Implementation Details

[IMPLEMENTATION_DETAILS.md](docs/IMPLEMENTATION_DETAILS.md)

### Project Structure

[PROJECT STRUCTURE.md](docs/PROJECT%20STRUCTURE.md)

### Documentation Index

[DOCUMENTATION_INDEX.md](docs/DOCUMENTATION_INDEX.md)

### Quick Reference

[QUICK_REFERENCE.md](docs/QUICK_REFERENCE.md)

### Change Log

[CHANGE_LOG.md](docs/CHANGE_LOG.md)

---

## 🛠️ Configuration

Repo-lyzer supports configuration through environment variables and application settings.

Typical configuration includes:

```text
GitHub API Token
Analysis Interval
Log Level
Configuration File Path
```

Keep API tokens and other sensitive credentials outside the source code and configuration files that are committed to the repository.

---

## 🔍 Troubleshooting

### GitHub API Errors

Check that:

- Your GitHub token is valid.
- The token has the required repository access.
- GitHub API limits have not been exceeded.

### Docker Issues

Check the running containers:

```bash
docker compose ps
```

View application logs:

```bash
docker compose logs -f
```

### Build Issues

Download dependencies again:

```bash
go mod download
```

Then rebuild:

```bash
go build -o repo-lyzer .
```

---

## 📌 Project Status

Repo-lyzer is a Go-based repository analysis application designed for GitHub repository inspection, analytics, reporting, and scheduled analysis.

The project includes CLI commands, an interactive terminal interface, GitHub integration, analysis modules, export functionality, and Docker-based execution.
---
