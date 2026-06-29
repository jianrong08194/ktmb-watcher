# Dev Action Spec — KTB Watcher Initial Setup

## Task
Description

This is entirely new project, Project is to track malaysia KTMB train live location with Malaysia's official government open data portal provides public APIs for KTMB.

‌

Business Rules

1. GOlang for Backend
2. Alpine.js for frontend
3. no database is required

Acceptance criteria

1. Project is setup and submit to [https://github.com/jianrong08194/ktmb-watcher](https://github.com/jianrong08194/ktmb-watcher "smartCard-inline")
2. Golang and Alpine.js is setup
3. A simple hello page
4. Docker to compose everything

## Repository
https://github.com/jianrong08194/ktmb-watcher.git

## Files likely involved
-

## Direction
-

## Suggestion
-

## Q&A Transcript
**Developer:**
Task: KTB Watcher Initial Setup
Task description: Description

This is entirely new project, Project is to track malaysia KTMB train live location with Malaysia's official government open data portal provides public APIs for KTMB.

‌

Business Rules

1. GOlang for Backend
2. Alpine.js for frontend
3. no database is required

Acceptance criteria

1. Project is setup and submit to [https://github.com/jianrong08194/ktmb-watcher](https://github.com/jianrong08194/ktmb-watcher "smartCard-inline")
2. Golang and Alpine.js is setup
3. A simple hello page
4. Docker to compose everything
Repository: https://github.com/jianrong08194/ktmb-watcher.git

Hi, what do you need?

**Spec Assistant:**
Got it. To ensure I have a clear understanding for the KTB Watcher initial setup, please clarify the following:

**Project Structure and Files:**

1.  **Golang Backend:**
    *   What will be the main entry point file for the Golang application (e.g., `main.go`)?
    *   Are there any specific directories you'd like to see for organizing the Golang code (e.g., `cmd`, `internal`, `pkg`)?
    *   What web framework, if any, should be used for the Golang backend (e.g., `net/http`, Gin, Echo)?

2.  **Alpine.js Frontend:**
    *   Where should the frontend assets (HTML, JavaScript, CSS) be placed within the project structure?
    *   Will there be a separate directory for frontend code (e.g., `frontend`, `web`, `static`)?
    *   How will the Alpine.js code be integrated into the HTML? Will it be inline, or in separate `.js` files?

3.  **"Hello Page":**
    *   What should the "Hello Page" display exactly? Is it just plain text "Hello, World!" or something more specific to the KTB Watcher context?
    *   What will be the URL path for this "Hello Page" (e.g., `/`, `/hello`)?

**Docker Setup:**

4.  **Dockerfile(s):**
    *   Will there be separate Dockerfiles for the Golang backend and any potential frontend serving, or a single Dockerfile?
    *   What base images should be used for each Dockerfile? For Golang, are there preferred versions (e.g., `golang:1.21-alpine`)?

5.  **`docker-compose.yml`:**
    *   What services should be defined in the `docker-compose.yml` file? (Likely one for the backend, and potentially one for serving static frontend files if not handled by the backend).
    *   Are there any specific ports that need to be exposed by the containers?

**Integration and Deployment:**

6.  **Serving Frontend:**
    *   How should the Alpine.js frontend be served? Will the Golang backend serve the static files, or will a separate web server (like Nginx) be used within the Docker setup?

**Edge Cases/Future Considerations (for completeness):**

7.  **API Interaction:** Although no database is required and the focus is on setup, will the Golang backend be making any calls to the KTMB open data APIs during this initial setup phase, even if just to test connectivity? If so, which specific API endpoints are planned for this initial stage?

SPEC_STATUS: in_review


**Developer:**
1. I will be honest, this is my first time using Golang, you have to guide me on this
2. up to you; frontend; up to you
3 yes just plain text 
4. signle DockerFile for both
5. you decide
6. static file
7. this GET https://api.data.gov.my/gtfs-realtime/vehicle-position/ktmb


**Spec Assistant:**
Thanks for the clarification! Since this is your first time with Golang and you're open to suggestions, I'll provide some guidance to make the setup robust and follow common practices.

Here's a more detailed plan based on your feedback:

**Project Structure and Files:**

1.  **Golang Backend:**
    *   **Main Entry Point:** We'll use `main.go` in the root of the project.
    *   **Structure:** A simple structure will suffice for now. We'll have:
        *   `main.go`: The main application file.
        *   `go.mod` and `go.sum`: For Go module management.
        *   `Dockerfile`: To containerize the application.
        *   `static/`: A directory to hold our frontend static files (HTML, JS, CSS).

2.  **Alpine.js Frontend:**
    *   **Location:** All frontend assets will reside in the `static/` directory.
    *   **Integration:** We'll create a simple `index.html` file within `static/`. Alpine.js will be included via a CDN directly in this `index.html` for simplicity.

3.  **"Hello Page":**
    *   **Content:** The `static/index.html` will contain plain text, e.g., "KTMB Watcher is running!".
    *   **URL Path:** This page will be accessible at the root path (`/`).

**Docker Setup:**

4.  **Single Dockerfile:** We will create a single `Dockerfile` in the project root. This Dockerfile will build the Golang application and then copy the built binary and the `static` directory into a final image.

5.  **`docker-compose.yml`:**
    *   **Services:** We will define a single service, let's call it `ktmb-watcher`, which will use the `Dockerfile` we create.
    *   **Ports:** We'll expose port `8080` from the container to the host, which will be the port our Golang application listens on.

**Integration and Deployment:**

6.  **Serving Frontend:** The Golang backend will be responsible for serving the static files from the `static/` directory. We'll use the standard `net/http` package in Go to achieve this.

7.  **API Interaction (for initial setup):**
    *   The Golang backend will make a GET request to `https://api.data.gov.my/gtfs-realtime/vehicle-position/ktmb` when the application starts or on a specific endpoint. This is to confirm connectivity to the open data portal and can be a basic health check. We can return a simple status indicating if the API call was successful or not.

**Golang Specifics (Guidance for you):**

*   **`go.mod`:** When you first run `go mod init <module-path>` (e.g., `go mod init github.com/jianrong08194/ktmb-watcher`), this file will be created. It tracks your project's dependencies.
*   **`net/http`:** This is Go's built-in package for handling HTTP requests and responses. You'll use `http.HandleFunc` to map URLs to handler functions and `http.ListenAndServe` to start the server.
*   **Serving Static Files in Go:** You can use `http.FileServer` to serve files from a directory.
*   **Fetching API Data:** You'll use the `net/http` package to make GET requests to external APIs. The `encoding/json` package will be useful if the API returns JSON.

Given these details, I believe we have a solid plan.

SPEC_STATUS: satisfied

**Developer:**
yes we have a solid plan

**Spec Assistant:**
SPEC_STATUS: satisfied

