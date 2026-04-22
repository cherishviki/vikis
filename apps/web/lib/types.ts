export type PreferenceMode = "single" | "multi";
export type QuoteSource = "user" | "system";

export interface AuthUser {
  id: number;
  email: string;
  nickname: string;
  preferenceMode: PreferenceMode;
  isAdmin: boolean;
}

export interface AuthResponse {
  accessToken: string;
  accessTokenExpiresAt: string;
  refreshToken: string;
  refreshTokenExpiresAt: string;
  user: AuthUser;
}

export interface RefreshResponse {
  accessToken: string;
  accessTokenExpiresAt: string;
}

export interface FeedItem {
  source: QuoteSource;
  quoteId: number;
  content: string;
  nickname?: string;
  ownerId?: number;
  createdAt: string;
}

export interface FeedResponse {
  items: FeedItem[];
  nextCursor: string;
}

export interface VoiceUploadResult {
  uploadUrl: string;
  objectKey: string;
  publicUrl: string;
  maxSizeBytes: number;
  maxDurationSec: number;
}
