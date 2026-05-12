# ASCII-ART-WEB

A web application built in **Go** that transforms any text input into stylized **ASCII Art** through a browser interface. Simply type your text, pick a banner style, and get the result instantly — no external dependencies required.

## Features

- 🖥️ Clean web UI served on `localhost:8080`
- 🎨 Three built-in banner styles: **standard**, **shadow**, and **thinkertoy**
- ⚡ Lightweight HTTP server using Go's `net/http` package
- 📄 HTML template rendering with Go's `html/template`
- ✅ Proper HTTP status codes (200, 400, 404, 500)

## Usage

**1. Clone the repository**
```bash
git clone https://github.com/your-username/ascii-art-web.git
cd ascii-art-web
```

**2. Run the server**
```bash
go run .
```

**3. Open your browser**