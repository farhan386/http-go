# Go Multi-Site Dev Server

A simple, zero-dependency HTTP server written in Go for local web development. It allows you to serve multiple static frontend projects (HTML, CSS, JavaScript) simultaneously from anywhere on your computer, configured via a simple `config.json` file.

This is ideal for developers who need to test several projects at once without running multiple `serve` or `live-server` commands.

## Features

-   **Serve Multiple Sites:** Run a single server to handle all your local development projects.
-   **JSON Configuration:** All setup is handled in an easy-to-read `config.json` file.
-   **Zero Dependencies:** Uses only Go's standard library.
-   **Flexible Pathing:** Serves projects from absolute paths anywhere on your system (e.g., `C:/projects/a`, `D:/work/project-b`).
-   **Handles Spaces:** Correctly serves files from directories with spaces in their names.
-   **Two Operational Modes:**
    1.  **Port-Based:** Each project runs on a different port (e.g., `localhost:8080`, `localhost:8081`). **(Recommended)**
    2.  **Hostname-Based:** All projects run on one port, accessed with custom hostnames (e.g., `project-a.local:8080`, `project-b.local:8080`).

## Requirements

-   [Go](https://go.dev/doc/install) (version 1.18 or higher)

## Setup & Configuration

1.  Place the `main.go` and `config.json` files in a directory. Your project folders can be located anywhere else on your computer.

2.  Choose your desired operational mode below and configure your `config.json` accordingly.

---

### Mode 1: Port-Based Serving (Recommended)

This mode is the simplest. Each project is served on its own unique port. It **does not require editing your `hosts` file**.

#### 1. Configure `config.json`

The file should contain a JSON array, where each object defines a `port` and the `directory` to serve.

**`config.json` example:**
```json
[
  {
    "port": "8080",
    "directory": "C:/My Web Projects/Project Alpha"
  },
  {
    "port": "8081",
    "directory": "D:/projects/landing-page"
  },
  {
    "port": "9000",
    "directory": "C:/Users/YourUser/Desktop/react-app/build"
  }
]