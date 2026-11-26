import json, os, sqlite3
from http.server import BaseHTTPRequestHandler, HTTPServer

os.makedirs("/data", exist_ok=True)
DB = "/data/users.db"

def db():
    conn = sqlite3.connect(DB)
    conn.row_factory = sqlite3.Row
    return conn

with db() as c:
    c.execute("CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, email TEXT, password TEXT)")

class Handler(BaseHTTPRequestHandler):
    def send(self, code, data):
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(data).encode())

    def body(self):
        length = int(self.headers.get("Content-Length", 0))
        return json.loads(self.rfile.read(length)) if length else {}

    def do_GET(self):
        parts = self.path.strip("/").split("/")
        if parts == ["users"]:
            with db() as c:
                rows = [dict(r) for r in c.execute("SELECT id, name, email FROM users")]
            self.send(200, rows)
        elif len(parts) == 2 and parts[0] == "users":
            with db() as c:
                row = c.execute("SELECT id, name, email FROM users WHERE id=?", (parts[1],)).fetchone()
            self.send(200, dict(row)) if row else self.send(404, {"error": "No encontrado"})

    def do_POST(self):
        if self.path == "/users":
            d = self.body()
            with db() as c:
                cur = c.execute("INSERT INTO users (name, email, password) VALUES (?,?,?)", (d.get("name"), d.get("email"), d.get("password")))
                self.send(201, {"id": cur.lastrowid, "name": d.get("name"), "email": d.get("email")})

    def do_PUT(self):
        parts = self.path.strip("/").split("/")
        if len(parts) == 2 and parts[0] == "users":
            d = self.body()
            with db() as c:
                c.execute("UPDATE users SET name=?, email=? WHERE id=?", (d.get("name"), d.get("email"), parts[1]))
            self.send(200, {"id": int(parts[1]), "updated": True})

    def do_DELETE(self):
        parts = self.path.strip("/").split("/")
        if len(parts) == 2 and parts[0] == "users":
            with db() as c:
                c.execute("DELETE FROM users WHERE id=?", (parts[1],))
            self.send(200, {"deleted": True})

print("Users API escuchando en puerto 8000...")
HTTPServer(("0.0.0.0", 8000), Handler).serve_forever()