const GATEWAY_URL =
  process.env.NEXT_PUBLIC_GATEWAY_URL ?? "http://localhost:8080";

// ── Token helpers ─────────────────────────────────────────────────────────────

function getToken(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem("sentinel_token") ?? "";
}

export function setToken(token: string) {
  localStorage.setItem("sentinel_token", token);
}

// ── Base fetch ────────────────────────────────────────────────────────────────

async function apiFetch(path: string, init?: RequestInit) {
  const token = getToken();
  const res = await fetch(`${GATEWAY_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(init?.headers ?? {}),
    },
    // Server-side fetches: no default caching, always fresh.
    cache: "no-store",
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error ?? `HTTP ${res.status}`);
  }
  return res.json();
}

// ── Auth ──────────────────────────────────────────────────────────────────────

export async function register(email: string, password: string) {
  return apiFetch("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function login(email: string, password: string) {
  const data = await apiFetch("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
  if (data.access_token) setToken(data.access_token);
  return data;
}

// ── API Keys ──────────────────────────────────────────────────────────────────

export async function addAPIKey(payload: {
  label: string;
  provider: string;
  api_key: string;
  rpm_limit?: number;
  rph_limit?: number;
  daily_cost_limit?: number;
}) {
  return apiFetch("/api-keys/add", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function listAPIKeys() {
  return apiFetch("/api-keys");
}

export async function revokeAPIKey(id: string) {
  return apiFetch(`/api-keys/${id}`, { method: "DELETE" });
}

// ── Usage & Alerts ────────────────────────────────────────────────────────────

export async function getUsage(): Promise<any> {
  return apiFetch("/usage").catch(() => ({
    total_requests: 0,
    total_tokens: 0,
    total_cost: 0,
    breakdown: [],
  }));
}

export async function getAlerts(page = 1, limit = 20): Promise<any> {
  return apiFetch(`/alerts?page=${page}&limit=${limit}`).catch(() => ({ alerts: [] }));
}
