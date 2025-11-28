# Go WebSocket backend + recorder

This repository contains a minimal Go backend that accepts WebSocket connections on `/ws`, records incoming messages to `records.log`, and exposes the recorded file at `/records`.

Usage (PowerShell):

1. Ensure Go is installed (1.20+ recommended).

2. Fetch dependencies and build:

```powershell
cd 'd:/BSIT/INTERNSHIP 1/AI Hub/Backend Testing'
go mod tidy
go build -o server.exe .
```

3. Run the server:

```powershell
./server.exe
# server listens on :8080
```

4. Expose to the internet (optional) using ngrok (download from https://ngrok.com):

```powershell
ngrok.exe http 8080
```

Ngrok will print a public `https://...` URL. Use `wss://<your-ngrok-host>/ws` from your client to connect securely.

Using your Hostinger domain via Cloudflare (example: `aeronsarondo.site`)

- If you want the public endpoint to be `aeronsarondo.site`, you can either point a DNS record at a public server IP and proxy through Cloudflare, or use Cloudflare Tunnel (recommended when running locally behind NAT/firewall).

- Quick Cloudflare Tunnel (cloudflared) example — runs a connector that exposes your local `:8080` to `aeronsarondo.site`:

```powershell
# install cloudflared from https://developers.cloudflare.com/cloudflare-one/connections/connect-apps/
# run this to expose the local server (replace with your hostname)
cloudflared tunnel --url http://localhost:8080 --hostname aeronsarondo.site
```

- After starting the tunnel, connect from your client to:

```
wss://aeronsarondo.site/ws
```

- If you prefer a direct DNS approach (server has public IP):
	- In Hostinger, add an `A` record for `aeronsarondo.site` pointing to your server's public IP.
	- In Cloudflare, enable the proxy (orange cloud) for the record so Cloudflare will handle TLS and proxy WebSocket traffic. Set SSL/TLS mode to `Full` or `Full (strict)` and ensure your origin has a valid certificate for best security.

Environment variables

- You can set `PUBLIC_HOST` to tell the server what public hostname you plan to use (optional). This value is used only for logs/ack messages and does not change server routing.
- Example (PowerShell):

```powershell
$env:PUBLIC_HOST = 'aeronsarondo.site'
$env:PORT = '8080'
go build -o server.exe .
./server.exe
```

Notes:
- The server acknowledges each client message with a timestamp + `OK` payload.
- `records.log` is appended in the server working directory. Use `/records` to retrieve it.

Next steps I can do for you:
- Add authentication for the WebSocket endpoint
- Add structured JSON recording and rotation for logs
- Add a simple client script showing how to connect through the tunnel
