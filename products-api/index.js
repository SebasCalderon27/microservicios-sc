const http = require("http");
const fs = require("fs");
const { DatabaseSync } = require("node:sqlite");

fs.mkdirSync("/data", { recursive: true });
const db = new DatabaseSync("/data/products.db");
db.exec("CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, price REAL, description TEXT, stock INTEGER)");

const json = (res, code, data) => {
  res.writeHead(code, { "Content-Type": "application/json" });
  res.end(JSON.stringify(data));
};

http.createServer((req, res) => {
  const parts = req.url.split("/").filter(Boolean);
  let raw = "";
  req.on("data", c => (raw += c));
  req.on("end", () => {
    const body = raw ? JSON.parse(raw) : {};

    if (parts[0] === "products" && parts.length === 1) {
      if (req.method === "GET") return json(res, 200, db.prepare("SELECT * FROM products").all());
      if (req.method === "POST") {
        const info = db.prepare("INSERT INTO products (name, price, description, stock) VALUES (?,?,?,?)")
          .run(body.name, body.price, body.description || "", body.stock || 0);
        return json(res, 201, { id: Number(info.lastInsertRowid), ...body });
      }
    }

    if (parts[0] === "products" && parts.length === 2) {
      const id = Number(parts[1]);
      if (req.method === "GET") {
        const row = db.prepare("SELECT * FROM products WHERE id=?").get(id);
        return row ? json(res, 200, row) : json(res, 404, { error: "No encontrado" });
      }
      if (req.method === "PUT") {
        db.prepare("UPDATE products SET name=?, price=?, description=?, stock=? WHERE id=?")
          .run(body.name, body.price, body.description || "", body.stock || 0, id);
        return json(res, 200, { id, updated: true });
      }
      if (req.method === "DELETE") {
        db.prepare("DELETE FROM products WHERE id=?").run(id);
        return json(res, 200, { deleted: true });
      }
    }

    json(res, 404, { error: "Ruta no encontrada" });
  });
}).listen(8003, "0.0.0.0", () => console.log("Products API escuchando en puerto 8003..."));