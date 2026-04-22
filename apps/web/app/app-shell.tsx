"use client";

import { FormEvent, useEffect, useRef, useState } from "react";

import {
  addKeywords,
  createQuote,
  createReport,
  createTextComment,
  createVoiceComment,
  favoriteQuote,
  importSystemQuotes,
  issueVoiceUploadURL,
  likeQuote,
  loadMe,
  loadPrivateFeed,
  loadPublicFeed,
  login,
  refresh,
  register,
  updatePreference,
  uploadVoice,
} from "../lib/api";
import type { AuthUser, FeedItem, PreferenceMode } from "../lib/types";

const ACCESS_TOKEN_KEY = "vikings_access_token";
const REFRESH_TOKEN_KEY = "vikings_refresh_token";
const WHEEL_GAP_MS = 320;
const FLY_OUT_MS = 420;
const OPEN_IN_MS = 520;

export function AppShell() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [nickname, setNickname] = useState("");
  const [isRegister, setIsRegister] = useState(false);

  const [token, setToken] = useState("");
  const [refreshToken, setRefreshToken] = useState("");
  const [user, setUser] = useState<AuthUser | null>(null);
  const [mode, setMode] = useState<PreferenceMode>("multi");

  const [cursor, setCursor] = useState("");
  const [items, setItems] = useState<FeedItem[]>([]);
  const [index, setIndex] = useState(0);
  const [animState, setAnimState] =
    useState<"idle" | "fly-out" | "open-in">("open-in");

  const [newQuote, setNewQuote] = useState("");
  const [newComment, setNewComment] = useState("");
  const [reportReason, setReportReason] = useState("");
  const [visibility, setVisibility] = useState<"public" | "private">("public");
  const [composeOpen, setComposeOpen] = useState(false);
  const [adminOpen, setAdminOpen] = useState(false);
  const [recording, setRecording] = useState(false);
  const [voiceDraft, setVoiceDraft] = useState<{
    publicUrl: string;
    durationSec: number;
    sizeBytes: number;
  } | null>(null);
  const [systemQuotesInput, setSystemQuotesInput] = useState("");
  const [keywordInput, setKeywordInput] = useState("");

  const lastWheelTs = useRef(0);
  const touchStartY = useRef<number | null>(null);
  const movingRef = useRef(false);
  const recorderRef = useRef<MediaRecorder | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const chunksRef = useRef<Blob[]>([]);
  const recordStartRef = useRef(0);

  const current = items[index];

  useEffect(() => {
    const storedAccessToken = window.localStorage.getItem(ACCESS_TOKEN_KEY) ?? "";
    const storedRefreshToken = window.localStorage.getItem(REFRESH_TOKEN_KEY) ?? "";
    if (!storedAccessToken || !storedRefreshToken) {
      return;
    }

    void bootstrapSession(storedAccessToken, storedRefreshToken);
  }, []);

  useEffect(() => {
    if (!token || !user) {
      return;
    }
    void refreshFeed(true);
  }, [mode, token, user]);

  async function bootstrapSession(
    accessToken: string,
    refreshTokenValue: string,
  ): Promise<void> {
    try {
      const me = await loadMe(accessToken);
      setToken(accessToken);
      setRefreshToken(refreshTokenValue);
      setUser(me.user);
      setMode(me.user.preferenceMode);
    } catch {
      try {
        const refreshed = await refresh(refreshTokenValue);
        window.localStorage.setItem(ACCESS_TOKEN_KEY, refreshed.accessToken);
        const me = await loadMe(refreshed.accessToken);
        setToken(refreshed.accessToken);
        setRefreshToken(refreshTokenValue);
        setUser(me.user);
        setMode(me.user.preferenceMode);
      } catch {
        clearSession();
      }
    }
  }

  function persistSession(accessToken: string, refreshTokenValue: string) {
    window.localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
    window.localStorage.setItem(REFRESH_TOKEN_KEY, refreshTokenValue);
    setToken(accessToken);
    setRefreshToken(refreshTokenValue);
  }

  function clearSession() {
    window.localStorage.removeItem(ACCESS_TOKEN_KEY);
    window.localStorage.removeItem(REFRESH_TOKEN_KEY);
    setToken("");
    setRefreshToken("");
    setUser(null);
    setItems([]);
    setCursor("");
    setIndex(0);
  }

  async function refreshFeed(reset = false): Promise<void> {
    if (!token && mode === "single") {
      return;
    }
    setLoading(true);
    setError("");
    try {
      const feed =
        mode === "multi"
          ? await loadPublicFeed(reset ? "" : cursor)
          : await loadPrivateFeed(reset ? "" : cursor, token);
      if (reset) {
        setItems(feed.items);
        setIndex(0);
        setAnimState("open-in");
      } else {
        setItems((prev) => [...prev, ...feed.items]);
      }
      setCursor(feed.nextCursor);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function handleAuthSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      const data = isRegister
        ? await register(email, password, nickname)
        : await login(email, password);
      persistSession(data.accessToken, data.refreshToken);
      setUser(data.user);
      setMode(data.user.preferenceMode);
      setCursor("");
      setItems([]);
      setIndex(0);
      setPassword("");
      setNickname("");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function handleModeSwitch(nextMode: PreferenceMode) {
    if (!token || !user || nextMode === mode) {
      return;
    }
    setLoading(true);
    setError("");
    try {
      await updatePreference(nextMode, token);
      setMode(nextMode);
      setCursor("");
      setItems([]);
      setIndex(0);
      setUser({ ...user, preferenceMode: nextMode });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function handleCreateQuote(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !newQuote.trim()) {
      return;
    }
    setLoading(true);
    setError("");
    try {
      await createQuote(newQuote, visibility, token);
      setNewQuote("");
      setComposeOpen(false);
      await refreshFeed(true);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function handleLike() {
    if (!token || !current) {
      return;
    }
    try {
      await likeQuote(current.quoteId, current.source, token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleFavorite() {
    if (!token || !current) {
      return;
    }
    try {
      await favoriteQuote(current.quoteId, current.source, token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleComment(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !current || !newComment.trim()) {
      return;
    }
    try {
      await createTextComment(current.quoteId, current.source, newComment, token);
      setNewComment("");
      setVoiceDraft(null);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleReport() {
    if (!token || !current || !reportReason.trim()) {
      return;
    }
    try {
      await createReport("quote", current.source, current.quoteId, reportReason, token);
      setReportReason("");
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function startVoiceRecord() {
    if (!token || recording) {
      return;
    }
    setError("");
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const recorder = new MediaRecorder(stream, { mimeType: "audio/webm" });
      streamRef.current = stream;
      recorderRef.current = recorder;
      chunksRef.current = [];
      recordStartRef.current = Date.now();
      recorder.ondataavailable = (event: BlobEvent) => {
        if (event.data.size > 0) {
          chunksRef.current.push(event.data);
        }
      };
      recorder.onstop = () => {
        void finalizeVoiceRecord();
      };
      recorder.start();
      setRecording(true);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  function stopVoiceRecord() {
    const recorder = recorderRef.current;
    if (!recorder || recorder.state === "inactive") {
      return;
    }
    recorder.stop();
    setRecording(false);
  }

  async function finalizeVoiceRecord() {
    if (!token) {
      return;
    }
    setLoading(true);
    try {
      const blob = new Blob(chunksRef.current, { type: "audio/webm" });
      const sizeBytes = blob.size;
      const durationSec = Math.max(
        1,
        Math.round((Date.now() - recordStartRef.current) / 1000),
      );
      const upload = await issueVoiceUploadURL(durationSec, sizeBytes, token);
      await uploadVoice(upload.uploadUrl, blob, token);
      setVoiceDraft({
        publicUrl: upload.publicUrl,
        durationSec,
        sizeBytes,
      });
      setNewComment("");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      if (streamRef.current) {
        streamRef.current.getTracks().forEach((track) => track.stop());
        streamRef.current = null;
      }
      recorderRef.current = null;
      chunksRef.current = [];
      setLoading(false);
    }
  }

  async function handleSendVoiceComment() {
    if (!token || !current || !voiceDraft) {
      return;
    }
    try {
      await createVoiceComment(
        current.quoteId,
        current.source,
        voiceDraft.publicUrl,
        voiceDraft.durationSec,
        voiceDraft.sizeBytes,
        token,
      );
      setVoiceDraft(null);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleAdminImport(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !systemQuotesInput.trim()) {
      return;
    }
    try {
      const quotes = systemQuotesInput
        .split("\n")
        .map((line) => line.trim())
        .filter(Boolean)
        .map((content) => ({ content, category: "general" }));
      await importSystemQuotes(quotes, token);
      setSystemQuotesInput("");
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleAddKeywords(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !keywordInput.trim()) {
      return;
    }
    try {
      const keywords = keywordInput
        .split(/[,\n]/)
        .map((value) => value.trim())
        .filter(Boolean);
      await addKeywords(keywords, token);
      setKeywordInput("");
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function shiftTo(targetIndex: number) {
    if (movingRef.current || targetIndex === index || targetIndex < 0 || targetIndex >= items.length) {
      return;
    }
    movingRef.current = true;
    setAnimState("fly-out");
    await new Promise((resolve) => setTimeout(resolve, FLY_OUT_MS));
    setIndex(targetIndex);
    setAnimState("open-in");
    await new Promise((resolve) => setTimeout(resolve, OPEN_IN_MS));
    setAnimState("idle");
    movingRef.current = false;
  }

  async function onNext() {
    if (items.length === 0) {
      return;
    }
    const nextIndex = Math.min(index + 1, items.length - 1);
    await shiftTo(nextIndex);
    if (nextIndex >= items.length - 2 && cursor) {
      await refreshFeed(false);
    }
  }

  function onPrev() {
    if (items.length === 0) {
      return;
    }
    void shiftTo(Math.max(index - 1, 0));
  }

  function handleWheel(deltaY: number) {
    const now = Date.now();
    if (now - lastWheelTs.current < WHEEL_GAP_MS) {
      return;
    }
    lastWheelTs.current = now;
    if (deltaY > 0) {
      void onNext();
    } else {
      onPrev();
    }
  }

  if (!token || !user) {
    return (
      <div className="page auth-page">
        <div className="card">
          <h1>Vikings</h1>
          <p className="sub">匿名鼓励空间，完整重启版。</p>
          <form onSubmit={(event) => void handleAuthSubmit(event)} className="form">
            <input
              placeholder="邮箱"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
            />
            <input
              type="password"
              placeholder="密码 (>=8位)"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
            {isRegister ? (
              <input
                placeholder="匿名昵称"
                value={nickname}
                onChange={(event) => setNickname(event.target.value)}
              />
            ) : null}
            <button type="submit" disabled={loading}>
              {isRegister ? "注册" : "登录"}
            </button>
          </form>
          <button
            type="button"
            className="ghost"
            onClick={() => setIsRegister((value) => !value)}
          >
            {isRegister ? "已有账号，去登录" : "没有账号，去注册"}
          </button>
          {error ? <p className="error">{error}</p> : null}
        </div>
      </div>
    );
  }

  return (
    <div
      className="page app-page"
      onWheel={(event) => handleWheel(event.deltaY)}
      onTouchStart={(event) => {
        touchStartY.current = event.touches[0].clientY;
      }}
      onTouchEnd={(event) => {
        const startY = touchStartY.current;
        touchStartY.current = null;
        if (startY === null) {
          return;
        }
        const delta = startY - event.changedTouches[0].clientY;
        if (Math.abs(delta) < 30) {
          return;
        }
        if (delta > 0) {
          void onNext();
        } else {
          onPrev();
        }
      }}
    >
      <header className="overlay-top">
        <div className="brand-chip">Vikings</div>
        <div className="mode-switch">
          <button
            className={mode === "single" ? "active" : ""}
            onClick={() => void handleModeSwitch("single")}
          >
            单人
          </button>
          <button
            className={mode === "multi" ? "active" : ""}
            onClick={() => void handleModeSwitch("multi")}
          >
            多人
          </button>
        </div>
        <button
          type="button"
          className="compose-trigger"
          onClick={() => setComposeOpen((value) => !value)}
        >
          {composeOpen ? "收起发布" : "发布信封"}
        </button>
        {user.isAdmin ? (
          <button
            type="button"
            className="compose-trigger"
            onClick={() => setAdminOpen((value) => !value)}
          >
            {adminOpen ? "收起管理" : "管理"}
          </button>
        ) : null}
        <div className="nickname-chip">{user.nickname}</div>
        <button type="button" className="ghost small-ghost" onClick={clearSession}>
          退出
        </button>
      </header>

      {composeOpen ? (
        <section className="compose-pop">
          <form onSubmit={(event) => void handleCreateQuote(event)} className="compose-form">
            <textarea
              value={newQuote}
              onChange={(event) => setNewQuote(event.target.value)}
              placeholder="写一封给陌生人的鼓励信..."
              rows={3}
            />
            <div className="compose-row">
              <select
                value={visibility}
                onChange={(event) =>
                  setVisibility(event.target.value as "public" | "private")
                }
              >
                <option value="public">发布到多人模式</option>
                <option value="private">仅自己可见</option>
              </select>
              <button type="submit" disabled={loading}>
                发送
              </button>
            </div>
          </form>
        </section>
      ) : null}

      {adminOpen ? (
        <section className="admin-pop">
          <form className="admin-form" onSubmit={(event) => void handleAdminImport(event)}>
            <h3>导入系统语录</h3>
            <textarea
              rows={4}
              value={systemQuotesInput}
              onChange={(event) => setSystemQuotesInput(event.target.value)}
              placeholder="每行一条系统语录"
            />
            <button type="submit">导入语录</button>
          </form>
          <form className="admin-form" onSubmit={(event) => void handleAddKeywords(event)}>
            <h3>添加敏感词</h3>
            <textarea
              rows={3}
              value={keywordInput}
              onChange={(event) => setKeywordInput(event.target.value)}
              placeholder="使用逗号或换行分隔"
            />
            <button type="submit">保存关键词</button>
          </form>
        </section>
      ) : null}

      <main className="feed-stage">
        {current ? (
          <article
            className={`quote-envelope stage-envelope ${animState}`}
            key={`${current.source}-${current.quoteId}-${index}`}
          >
            <p className="quote-content">{current.content}</p>
            <p className="quote-meta">
              {current.source === "system" ? "系统语录" : current.nickname || "匿名"}
            </p>
          </article>
        ) : (
          <article className="quote-envelope stage-envelope empty">
            暂无内容，先发布一封鼓励信。
          </article>
        )}

        <div className="swipe-tip">上滑或下滑，切换下一封信</div>

        <aside className="action-rail">
          <button type="button" onClick={() => void handleLike()} disabled={!current}>
            点赞
          </button>
          <button type="button" onClick={() => void handleFavorite()} disabled={!current}>
            收藏
          </button>
          {recording ? (
            <button type="button" onClick={stopVoiceRecord}>
              停止录音
            </button>
          ) : (
            <button
              type="button"
              onClick={() => void startVoiceRecord()}
              disabled={!current || loading}
            >
              语音评论
            </button>
          )}
          <button type="button" onClick={() => void handleSendVoiceComment()} disabled={!voiceDraft}>
            发送语音
          </button>
          <button type="button" onClick={() => void onNext()} disabled={!current}>
            下一封
          </button>
        </aside>

        <form className="comment-dock" onSubmit={(event) => void handleComment(event)}>
          <input
            placeholder="写下评论..."
            value={newComment}
            onChange={(event) => setNewComment(event.target.value)}
          />
          <button type="submit" disabled={!current}>
            发送评论
          </button>
        </form>

        <div className="report-dock">
          <input
            placeholder="举报原因..."
            value={reportReason}
            onChange={(event) => setReportReason(event.target.value)}
          />
          <button type="button" className="ghost action-ghost" onClick={() => void handleReport()}>
            举报
          </button>
        </div>

        {voiceDraft ? (
          <p className="voice-status">
            已录制 {voiceDraft.durationSec}s，点击右侧“发送语音”。
          </p>
        ) : null}
        {error ? <p className="error floating-error">{error}</p> : null}
      </main>
    </div>
  );
}
