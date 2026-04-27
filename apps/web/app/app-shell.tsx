"use client";

import type { CSSProperties, FormEvent } from "react";
import { useEffect, useRef, useState } from "react";

import {
  addKeywords,
  createQuote,
  createReport,
  createTextComment,
  createVoiceComment,
  favoriteQuote,
  importSystemQuotes,
  issueVoiceUploadURL,
  likeComment,
  likeQuote,
  loadComments,
  loadMe,
  loadPrivateFeed,
  loadPublicFeed,
  login,
  refresh,
  register,
  updatePreference,
  uploadVoice,
} from "../lib/api";
import type { AuthUser, FeedItem, PreferenceMode, QuoteComment } from "../lib/types";
import {
  AdminPanel,
  AuthSection,
  CommentsPanel,
  ComposePanel,
  LibraryBoard,
  MusicPanel,
  ReaderStage,
  ReportControl,
  SettingsPanel,
  TopNav,
  WelcomeGuide,
} from "./ui/app-sections";
import { THEME_PRESETS, type ThemePresetID } from "./ui/theme";

const ACCESS_TOKEN_KEY = "vikings_access_token";
const REFRESH_TOKEN_KEY = "vikings_refresh_token";
const THEME_PRESET_KEY = "vikings_theme_preset";
const SOUND_ENABLED_KEY = "vikings_sound_enabled";
const WHEEL_GAP_MS = 320;
const FLY_OUT_MS = 420;
const OPEN_IN_MS = 520;
const COMMENTS_PAGE_SIZE = 12;
const COMMENTS_POLL_MS = 5000;

const SWIPE_VARIANTS = ["fold", "tilt", "drift", "flip"] as const;

type SwipeVariant = (typeof SWIPE_VARIANTS)[number];
type SwipeDirection = "next" | "prev";
type AnimPhase = "idle" | "out" | "in";

export function AppShell() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [welcomeGuideOpen, setWelcomeGuideOpen] = useState(false);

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
  const [animPhase, setAnimPhase] = useState<AnimPhase>("in");
  const [animDirection, setAnimDirection] = useState<SwipeDirection>("next");
  const [animVariant, setAnimVariant] = useState<SwipeVariant>("fold");

  const [newQuote, setNewQuote] = useState("");
  const [reportReason, setReportReason] = useState("");
  const [reportOpen, setReportOpen] = useState(false);
  const [commentsOpen, setCommentsOpen] = useState(false);
  const [comments, setComments] = useState<QuoteComment[]>([]);
  const [commentsLoading, setCommentsLoading] = useState(false);
  const [commentsLoadingMore, setCommentsLoadingMore] = useState(false);
  const [commentsCursor, setCommentsCursor] = useState("");
  const [commentText, setCommentText] = useState("");
  const [visibility, setVisibility] = useState<"public" | "private">("public");
  const [composeOpen, setComposeOpen] = useState(false);
  const [adminOpen, setAdminOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [musicOpen, setMusicOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [libraryOpen, setLibraryOpen] = useState(false);
  const [recording, setRecording] = useState(false);
  const [voiceDraft, setVoiceDraft] = useState<{
    publicUrl: string;
    durationSec: number;
    sizeBytes: number;
  } | null>(null);
  const [systemQuotesInput, setSystemQuotesInput] = useState("");
  const [keywordInput, setKeywordInput] = useState("");
  const [themePresetID, setThemePresetID] = useState<ThemePresetID>("amber");
  const [soundEnabled, setSoundEnabled] = useState(true);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [actionFeedback, setActionFeedback] = useState<"" | "like" | "favorite" | "comment">("");

  const lastWheelTs = useRef(0);
  const touchStartY = useRef<number | null>(null);
  const movingRef = useRef(false);
  const recorderRef = useRef<MediaRecorder | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const chunksRef = useRef<Blob[]>([]);
  const recordStartRef = useRef(0);
  const lastVariantRef = useRef<SwipeVariant>("fold");
  const audioContextRef = useRef<AudioContext | null>(null);
  const commentsListRef = useRef<HTMLDivElement | null>(null);
  const composeTriggerRef = useRef<HTMLDivElement | null>(null);
  const composeWrapRef = useRef<HTMLDivElement | null>(null);
  const settingsTriggerRef = useRef<HTMLDivElement | null>(null);
  const settingsWrapRef = useRef<HTMLDivElement | null>(null);
  const musicTriggerRef = useRef<HTMLDivElement | null>(null);
  const musicWrapRef = useRef<HTMLDivElement | null>(null);
  const adminTriggerRef = useRef<HTMLDivElement | null>(null);
  const adminWrapRef = useRef<HTMLDivElement | null>(null);
  const commentsTriggerRef = useRef<HTMLDivElement | null>(null);
  const commentsWrapRef = useRef<HTMLDivElement | null>(null);
  const reportWrapRef = useRef<HTMLDivElement | null>(null);
  const userMenuRef = useRef<HTMLDivElement | null>(null);

  const current = items[index];
  const activeTheme =
    THEME_PRESETS.find((preset) => preset.id === themePresetID) ?? THEME_PRESETS[0];

  useEffect(() => {
    const storedTheme = window.localStorage.getItem(THEME_PRESET_KEY);
    const storedSound = window.localStorage.getItem(SOUND_ENABLED_KEY);
    if (storedTheme && THEME_PRESETS.some((preset) => preset.id === storedTheme)) {
      setThemePresetID(storedTheme as ThemePresetID);
    }
    if (storedSound) {
      setSoundEnabled(storedSound === "1");
    }

    const media = window.matchMedia("(prefers-reduced-motion: reduce)");
    const syncMotion = () => setReducedMotion(media.matches);
    syncMotion();
    media.addEventListener("change", syncMotion);

    const storedAccessToken = window.localStorage.getItem(ACCESS_TOKEN_KEY) ?? "";
    const storedRefreshToken = window.localStorage.getItem(REFRESH_TOKEN_KEY) ?? "";
    if (storedAccessToken && storedRefreshToken) {
      void bootstrapSession(storedAccessToken, storedRefreshToken);
    }

    return () => {
      media.removeEventListener("change", syncMotion);
    };
  }, []);

  useEffect(() => {
    window.localStorage.setItem(THEME_PRESET_KEY, themePresetID);
  }, [themePresetID]);

  useEffect(() => {
    window.localStorage.setItem(SOUND_ENABLED_KEY, soundEnabled ? "1" : "0");
  }, [soundEnabled]);

  useEffect(() => {
    if (!token || !user) {
      return;
    }
    void refreshFeed(true);
  }, [mode, token, user]);

  useEffect(() => {
    if (!commentsOpen || !current || !token) {
      return;
    }
    void fetchComments({ quoteId: current.quoteId, source: current.source, reset: true });
  }, [commentsOpen, current?.quoteId, current?.source, token]);

  useEffect(() => {
    if (!commentsOpen || !current || !token) {
      return;
    }
    const timer = window.setInterval(() => {
      void fetchComments({
        quoteId: current.quoteId,
        source: current.source,
        reset: true,
        limitOverride: Math.max(comments.length, COMMENTS_PAGE_SIZE),
        silent: true,
      });
    }, COMMENTS_POLL_MS);
    return () => window.clearInterval(timer);
  }, [commentsOpen, comments.length, current?.quoteId, current?.source, token]);

  useEffect(() => {
    if (!actionFeedback) {
      return;
    }
    const timer = window.setTimeout(() => setActionFeedback(""), 520);
    return () => window.clearTimeout(timer);
  }, [actionFeedback]);

  useEffect(() => {
    function handleOutsidePointer(event: PointerEvent) {
      const target = event.target as Node | null;
      if (!target) {
        return;
      }
      if (
        composeOpen &&
        composeWrapRef.current &&
        !composeWrapRef.current.contains(target) &&
        !composeTriggerRef.current?.contains(target)
      ) {
        setComposeOpen(false);
      }
      if (
        settingsOpen &&
        settingsWrapRef.current &&
        !settingsWrapRef.current.contains(target) &&
        !settingsTriggerRef.current?.contains(target)
      ) {
        setSettingsOpen(false);
      }
      if (
        musicOpen &&
        musicWrapRef.current &&
        !musicWrapRef.current.contains(target) &&
        !musicTriggerRef.current?.contains(target)
      ) {
        setMusicOpen(false);
      }
      if (
        adminOpen &&
        adminWrapRef.current &&
        !adminWrapRef.current.contains(target) &&
        !adminTriggerRef.current?.contains(target)
      ) {
        setAdminOpen(false);
      }
      if (
        commentsOpen &&
        commentsWrapRef.current &&
        !commentsWrapRef.current.contains(target) &&
        !commentsTriggerRef.current?.contains(target)
      ) {
        setCommentsOpen(false);
      }
      if (reportOpen && reportWrapRef.current && !reportWrapRef.current.contains(target)) {
        setReportOpen(false);
      }
      if (userMenuOpen && userMenuRef.current && !userMenuRef.current.contains(target)) {
        setUserMenuOpen(false);
      }
    }

    document.addEventListener("pointerdown", handleOutsidePointer);
    return () => {
      document.removeEventListener("pointerdown", handleOutsidePointer);
    };
  }, [adminOpen, commentsOpen, composeOpen, musicOpen, reportOpen, settingsOpen, userMenuOpen]);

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
    setComments([]);
    setCommentsCursor("");
    setCommentsOpen(false);
    setSettingsOpen(false);
    setMusicOpen(false);
    setUserMenuOpen(false);
    setLibraryOpen(false);
  }

  function getAudioContext(): AudioContext | null {
    if (typeof window === "undefined") {
      return null;
    }
    const AudioContextClass = window.AudioContext;
    if (!AudioContextClass) {
      return null;
    }
    if (!audioContextRef.current) {
      audioContextRef.current = new AudioContextClass();
    }
    return audioContextRef.current;
  }

  function playInteractionSound(kind: "swipe" | "like" | "favorite" | "comment" | "panel") {
    if (!soundEnabled || reducedMotion) {
      return;
    }
    const audio = getAudioContext();
    if (!audio) {
      return;
    }
    if (audio.state === "suspended") {
      void audio.resume();
    }
    const now = audio.currentTime;
    const oscillator = audio.createOscillator();
    const gain = audio.createGain();
    oscillator.connect(gain);
    gain.connect(audio.destination);

    switch (kind) {
      case "swipe":
        oscillator.type = "triangle";
        oscillator.frequency.setValueAtTime(420, now);
        oscillator.frequency.exponentialRampToValueAtTime(180, now + 0.14);
        gain.gain.setValueAtTime(0.0001, now);
        gain.gain.exponentialRampToValueAtTime(0.045, now + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.14);
        oscillator.start(now);
        oscillator.stop(now + 0.16);
        break;
      case "like":
        oscillator.type = "sine";
        oscillator.frequency.setValueAtTime(510, now);
        oscillator.frequency.exponentialRampToValueAtTime(660, now + 0.08);
        gain.gain.setValueAtTime(0.0001, now);
        gain.gain.exponentialRampToValueAtTime(0.04, now + 0.03);
        gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.12);
        oscillator.start(now);
        oscillator.stop(now + 0.14);
        break;
      case "favorite":
        oscillator.type = "square";
        oscillator.frequency.setValueAtTime(370, now);
        oscillator.frequency.exponentialRampToValueAtTime(560, now + 0.07);
        gain.gain.setValueAtTime(0.0001, now);
        gain.gain.exponentialRampToValueAtTime(0.03, now + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.1);
        oscillator.start(now);
        oscillator.stop(now + 0.12);
        break;
      case "comment":
      case "panel":
        oscillator.type = "triangle";
        oscillator.frequency.setValueAtTime(kind === "panel" ? 300 : 250, now);
        oscillator.frequency.exponentialRampToValueAtTime(420, now + 0.09);
        gain.gain.setValueAtTime(0.0001, now);
        gain.gain.exponentialRampToValueAtTime(0.03, now + 0.03);
        gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.13);
        oscillator.start(now);
        oscillator.stop(now + 0.14);
        break;
    }
  }

  function chooseNextVariant(): SwipeVariant {
    const pool = SWIPE_VARIANTS.filter((variant) => variant !== lastVariantRef.current);
    const next = pool[Math.floor(Math.random() * pool.length)] ?? "fold";
    lastVariantRef.current = next;
    return next;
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
          ? await loadPublicFeed(reset ? "" : cursor, token)
          : await loadPrivateFeed(reset ? "" : cursor, token);
      if (reset) {
        setItems(feed.items);
        setIndex(0);
        setAnimPhase("in");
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
    const normalizedEmail = email.trim();
    const normalizedNickname = nickname.trim();
    if (!normalizedEmail) {
      setError("请输入邮箱。");
      return;
    }
    if (!password) {
      setError("请输入密码。");
      return;
    }
    if (isRegister && !normalizedNickname) {
      setError("请输入匿名昵称。");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const data = isRegister
        ? await register(normalizedEmail, password, normalizedNickname)
        : await login(normalizedEmail, password);
      persistSession(data.accessToken, data.refreshToken);
      setUser(data.user);
      setMode(data.user.preferenceMode);
      setCursor("");
      setItems([]);
      setIndex(0);
      setComments([]);
      setCommentsCursor("");
      setCommentsOpen(false);
      setPassword("");
      setNickname("");
      if (isRegister) {
        setWelcomeGuideOpen(true);
      }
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
      const result = await likeQuote(current.quoteId, current.source, token);
      patchCurrentItem({
        liked: Boolean(result.liked),
        favorited: current.favorited,
        likeCount: result.likeCount,
        favoriteCount: result.favoriteCount,
        commentCount: result.commentCount,
      });
      setActionFeedback("like");
      playInteractionSound("like");
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function handleFavorite() {
    if (!token || !current) {
      return;
    }
    try {
      const result = await favoriteQuote(current.quoteId, current.source, token);
      patchCurrentItem({
        liked: current.liked,
        favorited: Boolean(result.favorited),
        likeCount: result.likeCount,
        favoriteCount: result.favoriteCount,
        commentCount: result.commentCount,
      });
      setActionFeedback("favorite");
      playInteractionSound("favorite");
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
      setReportOpen(false);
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
      playInteractionSound("panel");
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
      const durationSec = Math.max(1, Math.round((Date.now() - recordStartRef.current) / 1000));
      const upload = await issueVoiceUploadURL(durationSec, sizeBytes, token);
      await uploadVoice(upload.uploadUrl, blob, token);
      setVoiceDraft({
        publicUrl: upload.publicUrl,
        durationSec,
        sizeBytes,
      });
      setCommentText("");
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

  async function handleCommentSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token || !current) {
      return;
    }
    try {
      if (voiceDraft) {
        const result = await createVoiceComment(
          current.quoteId,
          current.source,
          voiceDraft.publicUrl,
          voiceDraft.durationSec,
          voiceDraft.sizeBytes,
          token,
        );
        setVoiceDraft(null);
        patchCurrentItem({ commentCount: result.commentCount });
        setComments((prev) => [result.comment, ...prev]);
      } else if (commentText.trim()) {
        const result = await createTextComment(current.quoteId, current.source, commentText, token);
        setCommentText("");
        patchCurrentItem({ commentCount: result.commentCount });
        setComments((prev) => [result.comment, ...prev]);
      } else {
        return;
      }
      setCommentsOpen(true);
      setActionFeedback("comment");
      playInteractionSound("comment");
      void fetchComments({
        quoteId: current.quoteId,
        source: current.source,
        reset: true,
        limitOverride: Math.max(comments.length + 1, COMMENTS_PAGE_SIZE),
        silent: true,
      });
    } catch (err) {
      setError((err as Error).message);
    }
  }

  async function fetchComments(options: {
    quoteId: number;
    source: FeedItem["source"];
    reset: boolean;
    limitOverride?: number;
    silent?: boolean;
  }) {
    if (!token) {
      return;
    }
    const limit = options.limitOverride ?? COMMENTS_PAGE_SIZE;
    if (options.reset) {
      if (!options.silent) {
        setCommentsLoading(true);
      }
      try {
        const result = await loadComments(options.quoteId, options.source, "", limit, token);
        setComments(result.comments);
        setCommentsCursor(result.nextCursor);
      } catch (err) {
        setError((err as Error).message);
      } finally {
        if (!options.silent) {
          setCommentsLoading(false);
        }
      }
      return;
    }

    if (!commentsCursor || commentsLoadingMore) {
      return;
    }
    setCommentsLoadingMore(true);
    try {
      const result = await loadComments(options.quoteId, options.source, commentsCursor, COMMENTS_PAGE_SIZE, token);
      setComments((prev) => [...prev, ...result.comments]);
      setCommentsCursor(result.nextCursor);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setCommentsLoadingMore(false);
    }
  }

  async function handleCommentLike(commentId: number) {
    if (!token || !current) {
      return;
    }
    try {
      const result = await likeComment(commentId, token);
      setComments((prev) =>
        prev.map((comment) =>
          comment.id === commentId
            ? {
                ...comment,
                liked: result.liked,
                likeCount: result.likeCount,
                updatedAt: new Date().toISOString(),
              }
            : comment,
        ),
      );
      playInteractionSound("like");
      void fetchComments({
        quoteId: current.quoteId,
        source: current.source,
        reset: true,
        limitOverride: Math.max(comments.length, COMMENTS_PAGE_SIZE),
        silent: true,
      });
    } catch (err) {
      setError((err as Error).message);
    }
  }

  function patchCurrentItem(patch: Partial<FeedItem>) {
    setItems((prev) =>
      prev.map((item, itemIndex) =>
        itemIndex === index ? { ...item, ...patch } : item,
      ),
    );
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

  async function shiftTo(targetIndex: number, direction: SwipeDirection) {
    if (movingRef.current || targetIndex === index || targetIndex < 0 || targetIndex >= items.length) {
      return;
    }
    movingRef.current = true;
    setAnimDirection(direction);
    setAnimVariant(chooseNextVariant());
    playInteractionSound("swipe");

    if (reducedMotion) {
      setIndex(targetIndex);
      setAnimPhase("idle");
      movingRef.current = false;
      return;
    }

    setAnimPhase("out");
    await new Promise((resolve) => setTimeout(resolve, FLY_OUT_MS));
    setIndex(targetIndex);
    setAnimPhase("in");
    await new Promise((resolve) => setTimeout(resolve, OPEN_IN_MS));
    setAnimPhase("idle");
    movingRef.current = false;
  }

  async function onNext() {
    if (items.length === 0) {
      return;
    }
    const nextIndex = Math.min(index + 1, items.length - 1);
    await shiftTo(nextIndex, "next");
    if (nextIndex >= items.length - 2 && cursor) {
      await refreshFeed(false);
    }
  }

  function onPrev() {
    if (items.length === 0) {
      return;
    }
    void shiftTo(Math.max(index - 1, 0), "prev");
  }

  function handleWheel(deltaY: number) {
    if (libraryOpen) {
      return;
    }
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

  function handleCommentsScroll() {
    const node = commentsListRef.current;
    if (!node || !current) {
      return;
    }
    const nearBottom = node.scrollHeight - node.scrollTop - node.clientHeight < 80;
    if (nearBottom && commentsCursor && !commentsLoadingMore) {
      void fetchComments({ quoteId: current.quoteId, source: current.source, reset: false });
    }
  }

  function toggleCommentsPanel() {
    setCommentsOpen((prev) => {
      const next = !prev;
      if (next) {
        playInteractionSound("panel");
      }
      return next;
    });
  }

  const pageStyle = {
    "--accent": activeTheme.accent,
    "--accent-strong": activeTheme.accentStrong,
    "--accent-soft": activeTheme.accentSoft,
    "--page-bg": activeTheme.pageBackground,
    "--page-glow": activeTheme.pageGlow,
    "--page-glow-soft": activeTheme.pageGlowSoft,
    "--paper-gradient": activeTheme.paperGradient,
    "--flap-gradient": activeTheme.flapGradient,
    "--base-gradient": activeTheme.baseGradient,
  } as CSSProperties;

  if (!token || !user) {
    return (
      <div className="page auth-page" style={pageStyle}>
        <AuthSection
          email={email}
          password={password}
          nickname={nickname}
          isRegister={isRegister}
          loading={loading}
          error={error}
          onSubmit={(event) => void handleAuthSubmit(event)}
          onEmailChange={setEmail}
          onPasswordChange={setPassword}
          onNicknameChange={setNickname}
          onToggleMode={() => setIsRegister((value) => !value)}
        />
      </div>
    );
  }

  return (
    <div
      className={`page app-page ${reducedMotion ? "reduced-motion" : ""}`}
      style={pageStyle}
      onWheel={(event) => handleWheel(event.deltaY)}
      onTouchStart={(event) => {
        if (libraryOpen) {
          return;
        }
        touchStartY.current = event.touches[0].clientY;
      }}
      onTouchEnd={(event) => {
        if (libraryOpen) {
          return;
        }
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
      <TopNav
        user={user}
        items={items}
        currentIndex={index}
        mode={mode}
        composeOpen={composeOpen}
        settingsOpen={settingsOpen}
        musicOpen={musicOpen}
        adminOpen={adminOpen}
        userMenuOpen={userMenuOpen}
        composeTriggerRef={composeTriggerRef}
        settingsTriggerRef={settingsTriggerRef}
        musicTriggerRef={musicTriggerRef}
        adminTriggerRef={adminTriggerRef}
        userMenuRef={userMenuRef}
        onModeSwitch={(nextMode) => void handleModeSwitch(nextMode)}
        onToggleCompose={() => setComposeOpen((value) => !value)}
        onToggleSettings={() => {
          setSettingsOpen((value) => !value);
          setMusicOpen(false);
          playInteractionSound("panel");
        }}
        onToggleMusic={() => {
          setMusicOpen((value) => !value);
          setSettingsOpen(false);
          playInteractionSound("panel");
        }}
        onToggleAdmin={() => setAdminOpen((value) => !value)}
        onToggleUserMenu={() => setUserMenuOpen((value) => !value)}
        onOpenLibrary={() => {
          setLibraryOpen(true);
          setCommentsOpen(false);
          playInteractionSound("panel");
        }}
        onSelectItem={(itemIndex) => {
          setLibraryOpen(false);
          void shiftTo(itemIndex, itemIndex >= index ? "next" : "prev");
        }}
        onLogout={clearSession}
      />

      {composeOpen ? (
        <ComposePanel
          panelRef={composeWrapRef}
          newQuote={newQuote}
          visibility={visibility}
          loading={loading}
          onSubmit={(event) => void handleCreateQuote(event)}
          onClose={() => setComposeOpen(false)}
          onQuoteChange={setNewQuote}
          onVisibilityChange={setVisibility}
        />
      ) : null}

      {settingsOpen ? (
        <SettingsPanel
          panelRef={settingsWrapRef}
          activeTheme={activeTheme}
          themePresetID={themePresetID}
          soundEnabled={soundEnabled}
          reducedMotion={reducedMotion}
          mode={mode}
          onClose={() => setSettingsOpen(false)}
          onThemeChange={setThemePresetID}
          onToggleSound={() => setSoundEnabled((value) => !value)}
        />
      ) : null}

      {musicOpen ? (
        <MusicPanel panelRef={musicWrapRef} onClose={() => setMusicOpen(false)} />
      ) : null}

      {adminOpen ? (
        <AdminPanel
          panelRef={adminWrapRef}
          systemQuotesInput={systemQuotesInput}
          keywordInput={keywordInput}
          onImport={(event) => void handleAdminImport(event)}
          onAddKeywords={(event) => void handleAddKeywords(event)}
          onSystemQuotesChange={setSystemQuotesInput}
          onKeywordChange={setKeywordInput}
        />
      ) : null}

      {welcomeGuideOpen ? (
        <WelcomeGuide onClose={() => setWelcomeGuideOpen(false)} />
      ) : null}

      <main className="feed-stage">
        <div className="ambient-orb ambient-orb-left" />
        <div className="ambient-orb ambient-orb-right" />

        {libraryOpen ? (
          <LibraryBoard
            items={items}
            currentIndex={index}
            onBack={() => setLibraryOpen(false)}
            onSelectItem={(itemIndex) => {
              setLibraryOpen(false);
              void shiftTo(itemIndex, itemIndex >= index ? "next" : "prev");
            }}
          />
        ) : (
          <div className={commentsOpen ? "stage-shell comments-layout" : "stage-shell"}>
            <ReaderStage
              current={current}
              mode={mode}
              index={index}
              animPhase={animPhase}
              animVariant={animVariant}
              animDirection={animDirection}
              actionFeedback={actionFeedback}
              commentsOpen={commentsOpen}
              voiceDraft={voiceDraft}
              commentsTriggerRef={commentsTriggerRef}
              onLike={() => void handleLike()}
              onFavorite={() => void handleFavorite()}
              onToggleComments={toggleCommentsPanel}
              onNext={() => void onNext()}
            />

            <CommentsPanel
              panelRef={commentsWrapRef}
              listRef={commentsListRef}
              user={user}
              commentsOpen={commentsOpen}
              commentsLoading={commentsLoading}
              commentsLoadingMore={commentsLoadingMore}
              comments={comments}
              commentText={commentText}
              voiceDraft={voiceDraft}
              recording={recording}
              loading={loading}
              current={current}
              onClose={() => setCommentsOpen(false)}
              onScroll={handleCommentsScroll}
              onSubmit={(event) => void handleCommentSubmit(event)}
              onCommentTextChange={setCommentText}
              onClearVoiceDraft={() => setVoiceDraft(null)}
              onStartRecord={() => void startVoiceRecord()}
              onStopRecord={stopVoiceRecord}
              onLikeComment={(commentId) => void handleCommentLike(commentId)}
            />
          </div>
        )}

        {!libraryOpen ? (
          <ReportControl
            wrapRef={reportWrapRef}
            reportOpen={reportOpen}
            reportReason={reportReason}
            onToggle={() => setReportOpen((value) => !value)}
            onReasonChange={setReportReason}
            onSubmit={() => void handleReport()}
          />
        ) : null}

        {error ? <p className="error floating-error">{error}</p> : null}
      </main>
    </div>
  );
}
