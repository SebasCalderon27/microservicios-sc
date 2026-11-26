import com.sun.net.httpserver.*;
import java.io.*;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.sql.*;

public class AuthApp {
    static final String URL = "jdbc:sqlite:/data/auth.db";

    public static void main(String[] args) throws Exception {
        new File("/data").mkdirs();
        try (Connection c = DriverManager.getConnection(URL); Statement s = c.createStatement()) {
            s.execute("CREATE TABLE IF NOT EXISTS auth (id INTEGER PRIMARY KEY AUTOINCREMENT, user TEXT, pass TEXT)");
            s.execute("INSERT OR IGNORE INTO auth (id, user, pass) VALUES (1, 'admin', '1234')");
        }

        HttpServer server = HttpServer.create(new InetSocketAddress(8001), 0);

        server.createContext("/health", ex -> respond(ex, 200, "{\"status\":\"OK\",\"service\":\"Auth API\"}"));

        server.createContext("/login", ex -> {
            if (!"POST".equals(ex.getRequestMethod())) { respond(ex, 405, "{}"); return; }
            String body = new String(ex.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
            String user = extract(body, "username");
            String pass = extract(body, "password");

            try (Connection c = DriverManager.getConnection(URL);
                 PreparedStatement ps = c.prepareStatement("SELECT * FROM auth WHERE user=? AND pass=?")) {
                ps.setString(1, user);
                ps.setString(2, pass);
                boolean ok = ps.executeQuery().next();
                respond(ex, ok ? 200 : 401, ok ? "{\"valid\":true,\"message\":\"Credenciales validas\"}"
                                               : "{\"valid\":false,\"message\":\"Credenciales invalidas\"}");
            } catch (Exception e) {
                respond(ex, 500, "{\"error\":\"" + e.getMessage() + "\"}");
            }
        });

        System.out.println("Auth API escuchando en puerto 8001...");
        server.start();
    }

    static String extract(String json, String key) {
        int i = json.indexOf("\"" + key + "\"");
        if (i < 0) return "";
        int start = json.indexOf("\"", json.indexOf(":", i)) + 1;
        return json.substring(start, json.indexOf("\"", start));
    }

    static void respond(HttpExchange ex, int code, String json) throws IOException {
        byte[] bytes = json.getBytes(StandardCharsets.UTF_8);
        ex.getResponseHeaders().set("Content-Type", "application/json");
        ex.sendResponseHeaders(code, bytes.length);
        ex.getResponseBody().write(bytes);
        ex.close();
    }
}