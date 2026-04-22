export type HealthCheck = {
  ok: boolean;
  message: string;
};

export type User = {
  id: number;
  name: string;
  email: string;
  created_at: string;
};

export type HealthResponse = {
  status: "ok" | "degraded";
  service: string;
  checks: {
    mysql: HealthCheck;
    redis: HealthCheck;
  };
};

const DEFAULT_API_BASE_URL = "http://localhost:8080";

export function getApiBaseUrl() {
  return process.env.NEXT_PUBLIC_API_BASE_URL ?? DEFAULT_API_BASE_URL;
}

export async function fetchHealth(): Promise<{
  data: HealthResponse | null;
  error: string | null;
}> {
  const baseUrl = getApiBaseUrl();

  try {
    const response = await fetch(`${baseUrl}/api/health`, {
      cache: "no-store",
    });
    const text = await response.text();
    const data = text ? (JSON.parse(text) as HealthResponse) : null;

    if (!response.ok) {
      return {
        data,
        error:
          data?.status === "degraded"
            ? "API dependencies are unavailable"
            : `API request failed with status ${response.status}`,
      };
    }

    return { data, error: null };
  } catch (error) {
    return {
      data: null,
      error: error instanceof Error ? error.message : "Unknown error",
    };
  }
}

type AuthPayload = {
  name?: string;
  email: string;
  password: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};

export async function postAuth(
  path: "/api/auth/register" | "/api/auth/login",
  payload: AuthPayload,
): Promise<AuthResponse> {
  const response = await fetch(`${getApiBaseUrl()}${path}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });

  const text = await response.text();
  const data = text ? JSON.parse(text) : null;

  if (!response.ok) {
    throw new Error(
      typeof data?.error === "string" ? data.error : "Authentication failed",
    );
  }

  return data as AuthResponse;
}

export async function fetchCurrentUser(token: string): Promise<User> {
  const response = await fetch(`${getApiBaseUrl()}/api/auth/me`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  const text = await response.text();
  const data = text ? JSON.parse(text) : null;

  if (!response.ok) {
    throw new Error(typeof data?.error === "string" ? data.error : "Unauthorized");
  }

  return data.user as User;
}
