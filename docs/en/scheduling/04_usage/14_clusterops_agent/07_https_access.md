# Secure HTTPS Access

This feature covers the dual listeners, certificate initialization, the shared token, login authentication, security response headers, deployment, and testing. It provides HTTPS access and shared token authentication for the `/ui` reference UI, `/api/v1/*`, and `/chat/stream`.

Access `https://<node-ip>:30443/ui/`: page navigation without a token returns 200 and the login page; `/ui/login` is the anonymous login page, and after login the service APIs are validated with `POST /api/v1/auth/check`. The HTTPS port in the container is 9743, exposed by the dedicated Service `agent-core-ui`. Port 9700 is kept over HTTP for CLI diagnosis, does not require the WebUI token, and cannot serve as a web entry point.

The common template is `mindx-dl`.

- `agent-core-webui-token`: an in-memory snapshot is taken at startup, and a 256-bit random value is generated only if the token does not exist. Rotation requires patching the Secret and restarting the Pod. The original value must match exactly: spaces are not trimmed, and case and hyphens are preserved.
- `agent-core-webui-tls`: initialized through the Kubernetes API with RSA 4096, SHA256, the InternalIP of all nodes, the Service DNS name, and serverAuth. The PEM format, key pair matching, validity period, and key usage are checked.
- Certificates are generated and exclusively managed by the component. No source validation is performed and no manual replacement procedure is designed; certificates are automatically re-signed when they expire, when the SAN set drifts, or when they are close to expiry. HTTPS is disabled when the material is invalid (PEM format, key pair matching, EKU, or not yet valid).
- A self-signed certificate is valid for 365 days and is re-signed automatically when it has less than 30 days of validity left, has expired, or when the SAN set drifts. `/ui` returns **200** and the login page when no token is presented. `/ui/login`, the login static resources, and the reference UI static resources are public, while the service APIs require a token. The permission to patch the TLS Secret is restricted by name, and token bootstrap does not update an existing value.
- Additional SANs can be supplied through `WEBUI_TLS_SANS` (comma-separated IP addresses or DNS names). The namespace and node IP are injected by the Downward API as `POD_NAMESPACE` and `HOST_IP`. If bootstrap or HTTPS binding fails, the system only logs a warning and disables HTTPS; no retry is performed within the process, and recovery requires a Pod restart.
- When the path exists but the token is invalid, **200** is returned with the body `{"ok": false, "error": {"code": "UNAUTHENTICATED"}}` and the `X-WebUI-Auth: unauthenticated` header. A path that does not exist is evaluated before authentication and always returns **404**.
- HTTPS requests share the in-process rate limit window (`WEBUI_RATELIMIT_MAX_REQUESTS` defaults to **600** and `WEBUI_RATELIMIT_WINDOW_SECONDS` defaults to **60** seconds). Exceeding the limit on a protected path returns **429**, while the login page and static resources remain accessible.
- The minimum TLS version is 1.2, and initialization occurs only once per app. An exception in the certificate, API, RBAC, or HTTPS listener does not stop HTTP.
- HTTPS responses carry HSTS, and all responses carry nosniff, DENY, CSP, and no-store. Certificates and tokens are not hot-loaded and are not rotated in the background.

The WebUI token shared by browsers and the LLM API Key are different credentials. The LLM configuration uses the server-side mechanism of the main repository. Before running a fault drill, confirm the dedicated namespace first.
