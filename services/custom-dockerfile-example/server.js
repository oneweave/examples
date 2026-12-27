import http from "node:http";
import crypto from "node:crypto";

const CORRELATION_ID_HEADER = "x-correlation-id";
const MAX_BODY_BYTES = 1024 * 1024; // 1 MiB

const PORT = Number(process.env.PORT || 8080);
const SERVICE_NAME = process.env.SERVICE_NAME || "custom-dockerfile-example";
const SERVICE_VERSION = process.env.SERVICE_VERSION || "1.0.0";
const ENVIRONMENT = process.env.ENVIRONMENT || "development";

function log(level, message, extra = {}) {
  console.log(
    JSON.stringify({
      time: new Date().toISOString(),
      level,
      msg: message,
      service: SERVICE_NAME,
      ...extra,
    }),
  );
}

function getCorrelationId(req, res) {
  const incoming = req.headers[CORRELATION_ID_HEADER];
  const cid =
    typeof incoming === "string" && incoming.trim() !== ""
      ? incoming.trim()
      : `node-${crypto.randomUUID()}`;
  res.setHeader("X-Correlation-ID", cid);
  return cid;
}

function sendJSON(res, status, payload) {
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    "Content-Type": "application/json; charset=utf-8",
    "Content-Length": Buffer.byteLength(body),
  });
  res.end(body);
}

function readJSONBody(req) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    let size = 0;

    req.on("data", (chunk) => {
      size += chunk.length;
      if (size > MAX_BODY_BYTES) {
        reject(new Error("BODY_TOO_LARGE"));
        req.destroy();
        return;
      }
      chunks.push(chunk);
    });

    req.on("end", () => {
      try {
        const text = Buffer.concat(chunks).toString("utf8");
        resolve(JSON.parse(text));
      } catch {
        reject(new Error("INVALID_JSON"));
      }
    });

    req.on("error", reject);
  });
}

const server = http.createServer(async (req, res) => {
  const cid = getCorrelationId(req, res);
  const url = new URL(req.url || "/", `http://${req.headers.host || "localhost"}`);
  const path = url.pathname;
  const method = req.method || "GET";

  if (method === "GET" && path === "/live") {
    return sendJSON(res, 200, {
      status: "ok",
      service: SERVICE_NAME,
      probe: "liveness",
      timestamp: new Date().toISOString(),
    });
  }

  if (method === "GET" && path === "/health") {
    return sendJSON(res, 200, {
      status: "ok",
      service: SERVICE_NAME,
      probe: "readiness",
      timestamp: new Date().toISOString(),
    });
  }

  if (method === "GET" && path === "/v1/hello") {
    return sendJSON(res, 200, {
      message: `hello from ${SERVICE_NAME}`,
      runtime: "node",
      service: SERVICE_NAME,
      version: SERVICE_VERSION,
      environment: ENVIRONMENT,
      correlationId: cid,
      timestamp: new Date().toISOString(),
    });
  }

  if (method === "POST" && path === "/v1/echo") {
    try {
      const payload = await readJSONBody(req);
      return sendJSON(res, 200, {
        service: SERVICE_NAME,
        runtime: "node",
        correlationId: cid,
        payload,
        timestamp: new Date().toISOString(),
      });
    } catch (err) {
      if (err.message === "BODY_TOO_LARGE") {
        return sendJSON(res, 413, { error: "request body too large" });
      }
      return sendJSON(res, 400, { error: "invalid JSON body" });
    }
  }

  if (path === "/live" || path === "/health" || path === "/v1/hello" || path === "/v1/echo") {
    return sendJSON(res, 405, { error: "method not allowed" });
  }

  return sendJSON(res, 404, { error: "not found" });
});

server.listen(PORT, "0.0.0.0", () => {
  log("INFO", "starting server", { port: PORT, version: SERVICE_VERSION });
});

function shutdown(signal) {
  log("INFO", "shutting down server", { signal });
  server.close(() => process.exit(0));
  setTimeout(() => process.exit(1), 10_000).unref();
}

process.on("SIGINT", () => shutdown("SIGINT"));
process.on("SIGTERM", () => shutdown("SIGTERM"));
