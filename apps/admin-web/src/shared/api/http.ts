export class ApiError extends Error {
  readonly status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export interface HttpGateway {
  request<T>(path: string, init?: RequestInit): Promise<T>;
  requestBlob(path: string): Promise<Blob>;
}

let refreshInFlight: Promise<string | null> | null = null;

function refreshAccessToken(baseUrl: string, refreshToken: string): Promise<string | null> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const response = await fetch(`${baseUrl}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refreshToken }),
      });
      if (!response.ok) return null;
      const session = (await response.json()) as {
        accessToken: string;
        refreshToken: string;
        user: unknown;
      };
      localStorage.setItem("accessToken", session.accessToken);
      localStorage.setItem("refreshToken", session.refreshToken);
      localStorage.setItem("user", JSON.stringify(session.user));
      return session.accessToken;
    })().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

export class FetchHttpGateway implements HttpGateway {
  private readonly baseUrl: string;
  private readonly token: () => string | null;

  constructor(baseUrl: string, token: () => string | null) {
    this.baseUrl = baseUrl;
    this.token = token;
  }

  async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const res = await this.authorizedFetch(path, init);
    const text = await res.text();
    const data = text ? JSON.parse(text) : {};
    if (!res.ok) throw new ApiError(data.error || res.statusText, res.status);
    return data as T;
  }

  async requestBlob(path: string): Promise<Blob> {
    const res = await this.authorizedFetch(path);
    if (!res.ok) {
      const text = await res.text();
      let message = res.statusText;
      try {
        message = JSON.parse(text).error || message;
      } catch {
        if (text) message = text;
      }
      throw new ApiError(message, res.status);
    }
    return res.blob();
  }

  private async authorizedFetch(path: string, init: RequestInit = {}) {
    const headers = new Headers(init.headers);
    if (!headers.has("Content-Type") && init.body && !(init.body instanceof FormData)) {
      headers.set("Content-Type", "application/json");
    }
    const tok = this.token();
    if (tok) headers.set("Authorization", `Bearer ${tok}`);
    const res = await fetch(`${this.baseUrl}${path}`, { ...init, headers });
    if (res.status !== 401 || path === "/auth/login" || path === "/auth/refresh") return res;

    const latestToken = this.token();
    if (latestToken && latestToken !== tok) {
      headers.set("Authorization", `Bearer ${latestToken}`);
      const retry = await fetch(`${this.baseUrl}${path}`, { ...init, headers });
      if (retry.status !== 401) return retry;
      this.expireSession();
      return retry;
    }
    const refreshToken = localStorage.getItem("refreshToken");
    if (refreshToken) {
      try {
        const accessToken = await refreshAccessToken(this.baseUrl, refreshToken);
        if (accessToken) {
          headers.set("Authorization", `Bearer ${accessToken}`);
          const retry = await fetch(`${this.baseUrl}${path}`, { ...init, headers });
          if (retry.status !== 401) return retry;
          this.expireSession();
          return retry;
        }
      } catch {
        this.expireSession();
        return res;
      }
    }
    this.expireSession();
    return res;
  }

  private expireSession() {
    localStorage.removeItem("accessToken");
    localStorage.removeItem("refreshToken");
    localStorage.removeItem("user");
    if (window.location.pathname !== "/login") window.location.replace("/login");
  }
}
