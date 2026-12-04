const http = require("http");
const fs = require("fs");

const DB_MODE = process.env.DB_MODE || "local";
const TABLE_NAME = process.env.TABLE_NAME || "products_table";

let db, docClient, commands;
if (DB_MODE === "aws") {
  const { DynamoDBClient } = require("@aws-sdk/client-dynamodb");
  const { DynamoDBDocumentClient, ScanCommand, GetCommand, PutCommand, UpdateCommand, DeleteCommand } = require("@aws-sdk/lib-dynamodb");
  docClient = DynamoDBDocumentClient.from(new DynamoDBClient({}));
  commands = { ScanCommand, GetCommand, PutCommand, UpdateCommand, DeleteCommand };
} else {
  const { DatabaseSync } = require("node:sqlite");
  fs.mkdirSync("/data", { recursive: true });
  db = new DatabaseSync("/data/products.db");
  db.exec("CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, price REAL, description TEXT, stock INTEGER)");
}

const json = (res, code, data) => {
  res.writeHead(code, { "Content-Type": "application/json" });
  res.end(JSON.stringify(data));
};

http.createServer((req, res) => {
  const parts = req.url.split("/").filter(Boolean);
  let raw = "";
  req.on("data", c => (raw += c));
  req.on("end", async () => {
    const body = raw ? JSON.parse(raw) : {};

    if (parts[0] === "products" && parts.length === 1) {
      if (req.method === "GET") {
        if (DB_MODE === "aws") {
          const out = await docClient.send(new commands.ScanCommand({ TableName: TABLE_NAME }));
          return json(res, 200, out.Items || []);
        }
        return json(res, 200, db.prepare("SELECT * FROM products").all());
      }
      if (req.method === "POST") {
        if (DB_MODE === "aws") {
          const item = { id: Date.now(), name: body.name, price: body.price, description: body.description || "", stock: body.stock || 0 };
          await docClient.send(new commands.PutCommand({ TableName: TABLE_NAME, Item: item }));
          return json(res, 201, item);
        }
        const info = db.prepare("INSERT INTO products (name, price, description, stock) VALUES (?,?,?,?)")
          .run(body.name, body.price, body.description || "", body.stock || 0);
        return json(res, 201, { id: Number(info.lastInsertRowid), ...body });
      }
    }

    if (parts[0] === "products" && parts.length === 2) {
      const id = Number(parts[1]);
      if (req.method === "GET") {
        if (DB_MODE === "aws") {
          const out = await docClient.send(new commands.GetCommand({ TableName: TABLE_NAME, Key: { id } }));
          return out.Item ? json(res, 200, out.Item) : json(res, 404, { error: "No encontrado" });
        }
        const row = db.prepare("SELECT * FROM products WHERE id=?").get(id);
        return row ? json(res, 200, row) : json(res, 404, { error: "No encontrado" });
      }
      if (req.method === "PUT") {
        if (DB_MODE === "aws") {
          await docClient.send(new commands.UpdateCommand({
            TableName: TABLE_NAME, Key: { id },
            UpdateExpression: "SET #n = :n, price = :p, description = :d, stock = :s",
            ExpressionAttributeNames: { "#n": "name" },
            ExpressionAttributeValues: { ":n": body.name, ":p": body.price, ":d": body.description || "", ":s": body.stock || 0 }
          }));
        } else {
          db.prepare("UPDATE products SET name=?, price=?, description=?, stock=? WHERE id=?")
            .run(body.name, body.price, body.description || "", body.stock || 0, id);
        }
        return json(res, 200, { id, updated: true });
      }
      if (req.method === "DELETE") {
        if (DB_MODE === "aws") {
          await docClient.send(new commands.DeleteCommand({ TableName: TABLE_NAME, Key: { id } }));
        } else {
          db.prepare("DELETE FROM products WHERE id=?").run(id);
        }
        return json(res, 200, { deleted: true });
      }
    }

    json(res, 404, { error: "Ruta no encontrada" });
  });
}).listen(8003, "0.0.0.0", () => console.log(`Products API escuchando en puerto 8003 (Modo: ${DB_MODE})...`));