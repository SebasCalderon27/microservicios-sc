import json, os, sqlite3, time
from http.server import BaseHTTPRequestHandler, HTTPServer

DB_MODE = os.getenv("DB_MODE", "local")
TABLE_NAME = os.getenv("TABLE_NAME", "users_table")

if DB_MODE == "aws":
    import boto3
    dynamodb = boto3.resource("dynamodb", region_name=os.getenv("AWS_REGION", "us-east-1"))
    table = dynamodb.Table(TABLE_NAME)
else:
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
        self.wfile.write(json.dumps(data, default=str).encode())

    def body(self):
        length = int(self.headers.get("Content-Length", 0))
        return json.loads(self.rfile.read(length)) if length else {}

    def do_GET(self):
        parts = self.path.strip("/").split("/")
        if parts == ["users"]:
            if DB_MODE == "aws":
                items = table.scan().get("Items", [])
                for i in items: i.pop("password", None)
                self.send(200, items)
            else:
                with db() as c:
                    rows = [dict(r) for r in c.execute("SELECT id, name, email FROM users")]
                self.send(200, rows)
        elif len(parts) == 2 and parts[0] == "users":
            if DB_MODE == "aws":
                item = table.get_item(Key={"id": int(parts[1])}).get("Item")
                if item: item.pop("password", None)
                self.send(200, item) if item else self.send(404, {"error": "No encontrado"})
            else:
                with db() as c:
                    row = c.execute("SELECT id, name, email FROM users WHERE id=?", (parts[1],)).fetchone()
                self.send(200, dict(row)) if row else self.send(404, {"error": "No encontrado"})

    def do_POST(self):
        if self.path == "/users":
            d = self.body()
            if DB_MODE == "aws":
                uid = int(time.time() * 1000)
                item = {"id": uid, "name": d.get("name"), "email": d.get("email"), "password": d.get("password")}
                table.put_item(Item=item)
                self.send(201, {"id": uid, "name": d.get("name"), "email": d.get("email")})
            else:
                with db() as c:
                    cur = c.execute("INSERT INTO users (name, email, password) VALUES (?,?,?)", (d.get("name"), d.get("email"), d.get("password")))
                    self.send(201, {"id": cur.lastrowid, "name": d.get("name"), "email": d.get("email")})

    def do_PUT(self):
        parts = self.path.strip("/").split("/")
        if len(parts) == 2 and parts[0] == "users":
            d = self.body()
            if DB_MODE == "aws":
                table.update_item(
                    Key={"id": int(parts[1])},
                    UpdateExpression="SET #n = :n, email = :e",
                    ExpressionAttributeNames={"#n": "name"},
                    ExpressionAttributeValues={":n": d.get("name"), ":e": d.get("email")}
                )
            else:
                with db() as c:
                    c.execute("UPDATE users SET name=?, email=? WHERE id=?", (d.get("name"), d.get("email"), parts[1]))
            self.send(200, {"id": int(parts[1]), "updated": True})

    def do_DELETE(self):
        parts = self.path.strip("/").split("/")
        if len(parts) == 2 and parts[0] == "users":
            if DB_MODE == "aws":
                table.delete_item(Key={"id": int(parts[1])})
            else:
                with db() as c:
                    c.execute("DELETE FROM users WHERE id=?", (parts[1],))
            self.send(200, {"deleted": True})

print(f"Users API escuchando en puerto 8000 (Modo: {DB_MODE})...")
HTTPServer(("0.0.0.0", 8000), Handler).serve_forever()