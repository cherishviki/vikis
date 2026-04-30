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
  liked: boolean;
  favorited: boolean;
  likeCount: number;
  favoriteCount: number;
  commentCount: number;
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

export interface InteractionResponse {
  liked?: boolean;
  favorited?: boolean;
  likeCount: number;
  favoriteCount: number;
  commentCount: number;
}

export interface CommentInteractionResponse {
  liked: boolean;
  likeCount: number;
}

export interface QuoteComment {
  id: number;
  userId: number;
  nickname: string;
  text?: string;
  voiceUrl?: string;
  voiceDurationSec?: number;
  voiceSizeBytes?: number;
  createdAt: string;
  updatedAt: string;
  liked: boolean;
  likeCount: number;
}

export interface CommentListResponse {
  comments: QuoteComment[];
  nextCursor: string;
}
