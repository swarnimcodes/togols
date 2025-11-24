# togols

A lightweight web service providing PDF manipulation tools.

## Features

- **PDF Unlock**: Remove password protection from encrypted PDFs

## Build

```bash
make build
```

This creates a release binary: `togols_linux_amd64_v0.0.1-alpha`

## Run

```bash
./togols_linux_amd64_v0.0.1-alpha
```

Server starts on `http://localhost:3000`

## API Usage

### Unlock PDF

**Endpoint:** `POST /tools/pdf/unlock`

**Request:**
- `pdf` (file): The password-protected PDF file
- `password` (form field): The PDF password

**Response:** Unlocked PDF file (`unlocked.pdf`)

**Example:**

```bash
curl -X POST http://localhost:3000/tools/pdf/unlock \
  -F "pdf=@locked.pdf" \
  -F "password=yourpassword" \
  -o unlocked.pdf
```

## Requirements

- Go 1.25.4 or higher

## License

MIT
