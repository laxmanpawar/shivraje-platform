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

export class FetchHttpGateway implements HttpGateway {
  private readonly baseUrl: string;
  private readonly token: () => string | null;

  constructor(baseUrl: string, token: () => string | null) {
    this.baseUrl = baseUrl;
    this.token = token;
  }

  async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const headers = new Headers(init.headers);
    if (!headers.has("Content-Type") && init.body && !(init.body instanceof FormData)) {
      headers.set("Content-Type", "application/json");
    }
    const tok = this.token();
    if (tok) headers.set("Authorization", `Bearer ${tok}`);
    const res = await fetch(`${this.baseUrl}${path}`, { ...init, headers });
    const text = await res.text();
    const data = text ? JSON.parse(text) : {};
    if (!res.ok) throw new ApiError(data.error || res.statusText, res.status);
    return data as T;
  }

  async requestBlob(path: string): Promise<Blob> {
    const headers = new Headers();
    const tok = this.token();
    if (tok) headers.set("Authorization", `Bearer ${tok}`);
    const res = await fetch(`${this.baseUrl}${path}`, { headers });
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
}
