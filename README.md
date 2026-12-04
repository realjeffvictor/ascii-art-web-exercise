
# ASCII Art Web

**Turn plain text into ASCII art through a simple web interface.**

ASCII Art Web is a Go-based web application that converts user-submitted text into ASCII art using predefined character-art styles (banners).

The project explores the fundamentals of web development with Go, focusing on the `net/http` package, HTML templates, HTTP form handling, and server-side application development.

---

## Project Overview

ASCII Art Web provides a simple browser-based interface where users can enter text, select an available ASCII art style, and generate the corresponding output.

Instead of running an ASCII art generator directly from the terminal, users can interact with it through a web browser.

The project was built as a practical exercise in understanding how Go handles HTTP requests, processes form submissions, renders HTML templates, and serves web applications.

---

## Features

- **Text-to-ASCII Conversion:** Transform plain text into ASCII art.
- **Multiple Banner Styles:** Generate ASCII art using available banner styles.
- **Browser Interface:** Interact with the generator through a simple web page.
- **Form Handling:** Accept and process user input through HTTP forms.
- **Server-Side Rendering:** Display generated ASCII art using HTML templates.
- **Error Handling:** Handle invalid input and unsuccessful requests.

---

## How It Works

1. A user opens the application in a web browser.
2. The user enters text into the input form.
3. The user selects an available ASCII art style.
4. The browser submits the form to the Go server.
5. The server processes the request and generates the ASCII art.
6. The generated output is returned and displayed in the browser.

---

## Technology Stack

| Category | Technology |
|---|---|
| Programming Language | Go (Golang) |
| HTTP Server | Go `net/http` |
| HTML Rendering | Go `html/template` |
| Frontend | HTML and CSS |
| Request Handling | HTTP Methods and Form Processing |
| Version Control | Git and GitHub |

---

## Project Structure

```text
ascii-art-web-exercise/
│
├── main.go
├── templates/
│   └── index.html
├── static/
│   └── style.css
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
│
├── go.mod
└── README.md
```

*Note: The structure above illustrates a possible organization. Adjust it to match the actual files in your repository.*

---

## Getting Started

### Prerequisites

- Go installed on your computer.
- Git installed.
- A web browser.

### Clone the Repository

```bash
git clone https://github.com/realjeffvictor/ascii-art-web-exercise.git
```

### Navigate into the Project

```bash
cd ascii-art-web-exercise
```

### Run the Application

```bash
go run .
```

Open your browser and visit:

```text
http://localhost:8080
```

*The port and startup command should match your actual application configuration.*

---

## Learning Objectives

This project provided practical experience with:

- Go programming fundamentals.
- Building HTTP servers using `net/http`.
- Handling HTTP GET and POST requests.
- Processing HTML form submissions.
- Rendering dynamic pages with Go HTML templates.
- Serving static files.
- Organizing a Go web application.
- Understanding the interaction between browsers and backend servers.

---

## Project Purpose

ASCII Art Web was built as a hands-on learning exercise to strengthen my understanding of Go and backend web development.

It demonstrates how fundamental programming concepts can be applied to build a functional web application without relying on a large web framework.

---

## Author

**Victor Isaac**

- LinkedIn: [Victor Isaac](https://www.linkedin.com/in/victoronjefuisaac)
- GitHub: [realjeffvictor](https://github.com/realjeffvictor)
- Portfolio: [realjeffvictor.github.io](https://realjeffvictor.github.io)

---

**Built with Go.**
