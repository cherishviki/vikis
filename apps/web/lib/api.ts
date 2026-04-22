export type HealthCheck = {
  ok: boolean;
  message: string;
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

export async function fetchHealth(): Promise<{
  data: HealthResponse | null;
  error: string | null;
}> {
  const baseUrl =
    process.env.NEXT_PUBLIC_API_BASE_URL ?? DEFAULT_API_BASE_URL;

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
