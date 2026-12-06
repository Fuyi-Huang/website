/**
 * Unified API contract shared across all frontend applications in the website monorepo.
 * All backend services return: { code: "OK" | "<ERROR_CODE>", message?: string, data?: T }
 */

export interface ApiEnvelope<T> {
  code: string;
  message?: string;
  data?: T;
}

export interface UnauthorizedPayload {
  login_url?: string;
  sso_base_url?: string;
}

export class ApiError<T = unknown> extends Error {
  status: number;
  code: string;
  data?: T;

  constructor(message: string, status: number, code: string, data?: T) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.data = data;
  }
}

export interface RequestOptions {
  method?: string;
  body?: unknown;
  headers?: HeadersInit;
  signal?: AbortSignal;
}

export interface ApiClientConfig {
  baseUrl?: string;
  onUnauthorized?: (info: UnauthorizedPayload) => void;
}

export async function apiRequest<T>(
  url: string,
  options: RequestOptions = {},
  onUnauthorized?: (info: UnauthorizedPayload) => void,
): Promise<T> {
  const method = (options.method ?? 'GET').toUpperCase();
  const headers = new Headers(options.headers);

  // Required by backend pkg/security CORSAndCSRF middleware for state-changing requests.
  if (!headers.has('X-Requested-With')) {
    headers.set('X-Requested-With', 'fetch');
  }

  let body: BodyInit | undefined;
  if (options.body instanceof FormData) {
    body = options.body;
  } else if (options.body !== undefined) {
    if (!headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }
    body = typeof options.body === 'string' ? options.body : JSON.stringify(options.body);
  }

  const resp = await fetch(url, {
    method,
    headers,
    body,
    credentials: 'include',
    signal: options.signal,
  });

  let payload: ApiEnvelope<T> | null = null;
  try {
    payload = (await resp.json()) as ApiEnvelope<T>;
  } catch {
    payload = null;
  }

  if (resp.status === 401 && onUnauthorized) {
    onUnauthorized((payload?.data as UnauthorizedPayload | undefined) ?? {});
  }

  if (!resp.ok || !payload || payload.code !== 'OK') {
    throw new ApiError(
      payload?.message || `请求失败 (${resp.status})`,
      resp.status,
      payload?.code || 'ERROR',
      payload?.data,
    );
  }

  return payload.data as T;
}

export function createApiClient(config: ApiClientConfig = {}) {
  const baseUrl = (config.baseUrl ?? '').replace(/\/+$/, '');
  return {
    request<T>(path: string, options: RequestOptions = {}): Promise<T> {
      const normalizedPath = path.startsWith('/') ? path : `/${path}`;
      return apiRequest<T>(`${baseUrl}${normalizedPath}`, options, config.onUnauthorized);
    },
  };
}
