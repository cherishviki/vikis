import type {
  AuthResponse,
  AuthUser,
  CommentInteractionResponse,
  CommentListResponse,
  FeedResponse,
  InteractionResponse,
  PreferenceMode,
  QuoteComment,
  QuoteSource,
  RefreshResponse,
  VoiceUploadResult,
} from "./types";

const API_BASE = `${process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080"}/api/v1`;

async function call<T>(
  path: string,
  init: RequestInit = {},
  token?: string,
): Promise<T> {
  const headers = new Headers(init.headers);
  if (!headers.has("Content-Type") && init.body) {
    headers.set("Content-Type", "application/json");
  }
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers,
  });
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error ?? "request failed");
  }
  return data as T;
}

export async function register(
  email: string,
  password: string,
  nickname: string,
): Promise<AuthResponse> {
  return call<AuthResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password, nickname }),
  });
}

export async function login(
  email: string,
  password: string,
): Promise<AuthResponse> {
  return call<AuthResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function refresh(
  refreshToken: string,
): Promise<RefreshResponse> {
  return call<RefreshResponse>("/auth/refresh", {
    method: "POST",
    body: JSON.stringify({ refreshToken }),
  });
}

export async function loadMe(token: string): Promise<{ user: AuthUser }> {
  return call<{ user: AuthUser }>("/auth/me", {}, token);
}

export async function updatePreference(
  mode: PreferenceMode,
  token: string,
): Promise<{ preferenceMode: PreferenceMode }> {
  return call<{ preferenceMode: PreferenceMode }>(
    "/users/me/preference-mode",
    {
      method: "PATCH",
      body: JSON.stringify({ preferenceMode: mode }),
    },
    token,
  );
}

export async function loadPublicFeed(
  cursor: string,
  token?: string,
): Promise<FeedResponse> {
  const query = new URLSearchParams({ mode: "multi", limit: "10" });
  if (cursor) {
    query.set("cursor", cursor);
  }
  return call<FeedResponse>(`/feed/public?${query.toString()}`, {}, token);
}

export async function loadPrivateFeed(
  cursor: string,
  token: string,
): Promise<FeedResponse> {
  const query = new URLSearchParams({ mode: "single", limit: "10" });
  if (cursor) {
    query.set("cursor", cursor);
  }
  return call<FeedResponse>(`/feed/private?${query.toString()}`, {}, token);
}

export async function createQuote(
  content: string,
  visibility: "public" | "private",
  token: string,
): Promise<void> {
  await call("/quotes", {
    method: "POST",
    body: JSON.stringify({ content, visibility }),
  }, token);
}

export async function likeQuote(
  quoteId: number,
  source: QuoteSource,
  token: string,
): Promise<InteractionResponse> {
  return call<InteractionResponse>(`/quotes/${quoteId}/like`, {
    method: "POST",
    body: JSON.stringify({ source }),
  }, token);
}

export async function favoriteQuote(
  quoteId: number,
  source: QuoteSource,
  token: string,
): Promise<InteractionResponse> {
  return call<InteractionResponse>(`/quotes/${quoteId}/favorite`, {
    method: "POST",
    body: JSON.stringify({ source }),
  }, token);
}

export async function createTextComment(
  quoteId: number,
  source: QuoteSource,
  text: string,
  token: string,
): Promise<{ comment: QuoteComment; commentCount: number }> {
  return call<{ comment: QuoteComment; commentCount: number }>(`/quotes/${quoteId}/comments`, {
    method: "POST",
    body: JSON.stringify({ source, text }),
  }, token);
}

export async function issueVoiceUploadURL(
  durationSec: number,
  sizeBytes: number,
  token: string,
): Promise<VoiceUploadResult> {
  return call<VoiceUploadResult>("/comments/voice/upload-url", {
    method: "POST",
    body: JSON.stringify({ durationSec, sizeBytes }),
  }, token);
}

export async function uploadVoice(
  uploadUrl: string,
  blob: Blob,
  token: string,
): Promise<void> {
  const response = await fetch(uploadUrl, {
    method: "PUT",
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "audio/webm",
    },
    body: blob,
  });
  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.error ?? "voice upload failed");
  }
}

export async function createVoiceComment(
  quoteId: number,
  source: QuoteSource,
  voiceUrl: string,
  voiceDurationSec: number,
  voiceSizeBytes: number,
  token: string,
): Promise<{ comment: QuoteComment; commentCount: number }> {
  return call<{ comment: QuoteComment; commentCount: number }>(`/quotes/${quoteId}/comments`, {
    method: "POST",
    body: JSON.stringify({
      source,
      voiceUrl,
      voiceDurationSec,
      voiceSizeBytes,
    }),
  }, token);
}

export async function loadComments(
  quoteId: number,
  source: QuoteSource,
  cursor: string,
  limit: number,
  token: string,
): Promise<CommentListResponse> {
  const query = new URLSearchParams({ source, limit: String(limit) });
  if (cursor) {
    query.set("cursor", cursor);
  }
  return call<CommentListResponse>(`/quotes/${quoteId}/comments?${query.toString()}`, {}, token);
}

export async function likeComment(
  commentId: number,
  token: string,
): Promise<CommentInteractionResponse> {
  return call<CommentInteractionResponse>(`/comments/${commentId}/like`, {
    method: "POST",
  }, token);
}

export async function createReport(
  targetType: string,
  targetSource: QuoteSource,
  targetId: number,
  reason: string,
  token: string,
): Promise<void> {
  await call("/reports", {
    method: "POST",
    body: JSON.stringify({ targetType, targetSource, targetId, reason }),
  }, token);
}

export async function importSystemQuotes(
  quotes: Array<{ content: string; category: string }>,
  token: string,
): Promise<void> {
  await call("/admin/system-quotes/import", {
    method: "POST",
    body: JSON.stringify({ quotes }),
  }, token);
}

export async function addKeywords(
  keywords: string[],
  token: string,
): Promise<void> {
  await call("/admin/moderation/keywords", {
    method: "POST",
    body: JSON.stringify({ keywords }),
  }, token);
}
