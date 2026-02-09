# ── Imports ───────────────────────────────────────────────────────
import argparse
import ipaddress
from fastapi import FastAPI, Request
from fastapi.responses import RedirectResponse, JSONResponse
import uvicorn




# ── Validate IPs ──────────────────────────────────────────────

def validar_ip(ip: str) -> str:
    try:
        ipaddress.ip_address(ip)
        return ip
    except ValueError:
        raise argparse.ArgumentTypeError(f"Invalid IP: '{ip}'")


# ── Argument Parsing ──────────────────────────────────────────

parser = argparse.ArgumentParser(description="Simple Load Balancer API.")
parser.add_argument("ips", nargs="+", type=validar_ip, help="List of server IPs.")
parser.add_argument("--port", type=int, default=8000, help="Load balancer port (default: 8000).")
args = parser.parse_args()
ipList = args.ips
# print(ipList)


LoadBalancer = []
usersInServer = []
for ip in ipList:
    LoadBalancer.append({ip: 0})    
# print(LoadBalancer)


# ── Load Balancer State ──────────────────────────────────────

# Each server is represented as { "ip": "connections"(int) }
servers: list[dict] = [{ip: 0} for ip in args.ips]

app = FastAPI(title="Job Load Balancer", version="1.0.0")


# ── Routes ────────────────────────────────────────────────────────

@app.get("/", summary="Load Balancer Info")
def root():
    return {
        "service": "Job Load Balancer",
        "algorithm": "Least Connections",
        "total_servers": len(servers),
    }


@app.get("/status", summary="Status of all servers")
def status():
    """Returns the current state of each server and the total connections."""
    total = sum(s["connections"] for s in servers)
    return {
        "servers": servers,
        "total_connections": total,
    }


@app.api_route(
    "/balance/{path:path}",
    methods=["GET", "POST", "PUT", "PATCH", "DELETE"],
    summary="Redirects to the least loaded server",
)
def balance(request: Request, path: str = ""):
    server = None
    for servers in LoadBalancer:
        for ip, users in servers:
            usersInServer.append(users)
            minUsers = min(usersInServer)
            server = LoadBalancer[usersInServer.index(minUsers)][0]
            LoadBalancer[usersInServer.index(minUsers)][1] += 1

    target_url = f"http://{server}/{path}"
    if request.url.query:
        target_url += f"?{request.url.query}"

    return RedirectResponse(
        url=target_url,
        status_code=307,  # preserves the original HTTP method
        headers={"X-Balanced-To": server},
    )

@app.post("/liberation/{ip}", summary="Releases a connection from a server")
def release_connection(ip: str):
    """
    Decrements the connection count for the specified server.
    Useful for when the backend server finishes handling a request.
    """
    for server in servers:
        if ip in server:
            if server[ip] > 0:
                server[ip] -= 1
            return {"message": f"Connection released on {ip}", "server": server}
    return JSONResponse(
        status_code=404,
        content={"error": f"Server {ip} not found in the pool."},
    )


# ── Entrypoint ───────────────────────────────────────────────────

if __name__ == "__main__":
    print(f"\nLoad Balancer starting on port {args.port}")
    print(f"Servers in the pool: {ipList}\n")
    uvicorn.run(app, host="0.0.0.0", port=args.port)
