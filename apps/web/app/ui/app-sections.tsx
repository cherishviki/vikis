import type { FormEvent, RefObject } from "react";

import type { AuthUser, FeedItem, PreferenceMode, QuoteComment } from "../../lib/types";
import { formatDisplayDate, getDisplayInitial, getReadableQuoteContent } from "./display";
import type { ThemePreset, ThemePresetID } from "./theme";
import { THEME_PRESETS } from "./theme";

type AuthSectionProps = {
  email: string;
  password: string;
  nickname: string;
  isRegister: boolean;
  loading: boolean;
  error: string;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onEmailChange: (value: string) => void;
  onPasswordChange: (value: string) => void;
  onNicknameChange: (value: string) => void;
  onToggleMode: () => void;
};

export function AuthSection({
  email,
  password,
  nickname,
  isRegister,
  loading,
  error,
  onSubmit,
  onEmailChange,
  onPasswordChange,
  onNicknameChange,
  onToggleMode,
}: AuthSectionProps) {
  return (
    <section className="auth-shell">
      <div className="auth-copy">
        <span className="auth-kicker">Vikings Letter Harbor</span>
        <h1>把鼓励、收藏和回应放进一封慢慢读的信。</h1>
        <p>
          在公开海域发现陌生人的短句，也可以把私密信笺只留给自己。点赞、收藏、文字评论和语音回应都在同一个阅读现场里完成。
        </p>
        <div className="auth-signal-grid" aria-label="功能概览">
          <div>
            <strong>公开 / 私密</strong>
            <span>多人海域与个人信箱随时切换</span>
          </div>
          <div>
            <strong>发布与收藏</strong>
            <span>写下新信，也保留读到的好句</span>
          </div>
          <div>
            <strong>评论与语音</strong>
            <span>用文字或一段声音轻轻回应</span>
          </div>
          <div>
            <strong>主题与声场</strong>
            <span>为不同心情切换色调和反馈</span>
          </div>
        </div>
      </div>

      <div className="auth-panel">
        <div className="auth-panel-head">
          <span className="brand-mark" />
          <div>
            <strong>Vikings</strong>
            <small>{isRegister ? "创建新的匿名身份" : "回到你的信海"}</small>
          </div>
        </div>
        <form onSubmit={onSubmit} className="form">
          <input
            type="email"
            placeholder="邮箱"
            value={email}
            autoComplete="email"
            required
            onChange={(event) => onEmailChange(event.target.value)}
          />
          <input
            type="password"
            placeholder="密码（至少 8 位）"
            value={password}
            autoComplete={isRegister ? "new-password" : "current-password"}
            required
            onChange={(event) => onPasswordChange(event.target.value)}
          />
          {isRegister ? (
            <input
              placeholder="匿名昵称"
              value={nickname}
              autoComplete="nickname"
              required
              onChange={(event) => onNicknameChange(event.target.value)}
            />
          ) : null}
          <button type="submit" disabled={loading}>
            {isRegister ? "注册并进入" : "登录"}
          </button>
        </form>
        <button type="button" className="ghost" onClick={onToggleMode}>
          {isRegister ? "已有账号，去登录" : "没有账号，去注册"}
        </button>
        {error ? <p className="error" role="alert">{error}</p> : null}
      </div>
    </section>
  );
}

type TopNavProps = {
  user: AuthUser;
  items: FeedItem[];
  currentIndex: number;
  mode: PreferenceMode;
  composeOpen: boolean;
  settingsOpen: boolean;
  musicOpen: boolean;
  adminOpen: boolean;
  userMenuOpen: boolean;
  composeTriggerRef: RefObject<HTMLDivElement | null>;
  settingsTriggerRef: RefObject<HTMLDivElement | null>;
  musicTriggerRef: RefObject<HTMLDivElement | null>;
  adminTriggerRef: RefObject<HTMLDivElement | null>;
  userMenuRef: RefObject<HTMLDivElement | null>;
  onModeSwitch: (mode: PreferenceMode) => void;
  onToggleCompose: () => void;
  onToggleSettings: () => void;
  onToggleMusic: () => void;
  onToggleAdmin: () => void;
  onToggleUserMenu: () => void;
  onOpenLibrary: () => void;
  onSelectItem: (index: number) => void;
  onLogout: () => void;
};

export function TopNav({
  user,
  items = [],
  currentIndex,
  mode,
  composeOpen,
  settingsOpen,
  musicOpen,
  adminOpen,
  userMenuOpen,
  composeTriggerRef,
  settingsTriggerRef,
  musicTriggerRef,
  adminTriggerRef,
  userMenuRef,
  onModeSwitch,
  onToggleCompose,
  onToggleSettings,
  onToggleMusic,
  onToggleAdmin,
  onToggleUserMenu,
  onOpenLibrary,
  onSelectItem,
  onLogout,
}: TopNavProps) {
  const likedItems = items
    .map((item, itemIndex) => ({ item, itemIndex }))
    .filter(({ item }) => item.liked);
  const favoritedItems = items
    .map((item, itemIndex) => ({ item, itemIndex }))
    .filter(({ item }) => item.favorited);

  return (
    <header className="overlay-top workbench-top">
      <div className="top-cluster nav-identity nav-library">
        <div className="profile-badge" aria-hidden="true">
          {getDisplayInitial(user.nickname)}
        </div>
        <div className="identity-copy">
          <small>航海者</small>
          <strong>{user.nickname}</strong>
        </div>
        <div className="library-pop" aria-label="我的喜欢和收藏">
          <div className="library-pop-head">
            <div>
              <span>我的</span>
              <strong>喜欢 / 收藏</strong>
            </div>
            <small>{likedItems.length + favoritedItems.length} 条</small>
          </div>
          <div className="library-pop-body">
            <SavedMiniList
              title="喜欢"
              items={likedItems}
              emptyText="还没有喜欢"
              activeIndex={currentIndex}
              limit={2}
              onSelectItem={onSelectItem}
            />
            <SavedMiniList
              title="收藏"
              items={favoritedItems}
              emptyText="还没有收藏"
              activeIndex={currentIndex}
              limit={2}
              onSelectItem={onSelectItem}
            />
          </div>
          <button type="button" className="library-more-link" onClick={onOpenLibrary}>
            查看更多
          </button>
        </div>
      </div>

      <div className="top-cluster nav-center">
        <div className="brand-chip">
          <span className="brand-mark" />
          <div className="brand-copy">
            <strong>Vikings</strong>
            <small>Letter Harbor</small>
          </div>
        </div>
        <div className="mode-switch">
          <button
            className={mode === "single" ? "active" : ""}
            type="button"
            onClick={() => onModeSwitch("single")}
          >
            私密
          </button>
          <button
            className={mode === "multi" ? "active" : ""}
            type="button"
            onClick={() => onModeSwitch("multi")}
          >
            公开
          </button>
        </div>
      </div>

      <div className="top-cluster top-actions">
        <div className="top-pop-wrap" ref={composeTriggerRef}>
          <button type="button" className="compose-trigger primary-tool" onClick={onToggleCompose}>
            {composeOpen ? "收起发布" : "发布信封"}
          </button>
        </div>
        <div className="top-pop-wrap" ref={settingsTriggerRef}>
          <button type="button" className="compose-trigger" onClick={onToggleSettings}>
            {settingsOpen ? "收起主题" : "主题"}
          </button>
        </div>
        <div className="top-pop-wrap" ref={musicTriggerRef}>
          <button type="button" className="compose-trigger" onClick={onToggleMusic}>
            {musicOpen ? "收起声场" : "声场"}
          </button>
        </div>
        {user.isAdmin ? (
          <div className="top-pop-wrap" ref={adminTriggerRef}>
            <button type="button" className="compose-trigger" onClick={onToggleAdmin}>
              {adminOpen ? "收起管理" : "管理"}
            </button>
          </div>
        ) : null}
        <div className="status-ribbon">
          <span className="status-dot" />
          <span>{mode === "multi" ? "多人海域" : "私密海域"}</span>
        </div>
        <div className="user-menu" ref={userMenuRef}>
          <button
            type="button"
            className={userMenuOpen ? "user-trigger is-open" : "user-trigger"}
            onClick={onToggleUserMenu}
          >
            <div className="nickname-chip">
              <span className="chip-label">航海者</span>
              <span>{user.nickname}</span>
            </div>
          </button>
          {userMenuOpen ? (
            <div className="user-pop">
              <div className="user-pop-meta">
                <strong>{user.nickname}</strong>
                <span>{user.email}</span>
              </div>
              <button type="button" className="user-pop-action" onClick={onLogout}>
                退出登录
              </button>
            </div>
          ) : null}
        </div>
      </div>
    </header>
  );
}

type ComposePanelProps = {
  panelRef: RefObject<HTMLElement | null>;
  newQuote: string;
  visibility: "public" | "private";
  loading: boolean;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onClose: () => void;
  onQuoteChange: (value: string) => void;
  onVisibilityChange: (value: "public" | "private") => void;
};

export function ComposePanel({
  panelRef,
  newQuote,
  visibility,
  loading,
  onSubmit,
  onClose,
  onQuoteChange,
  onVisibilityChange,
}: ComposePanelProps) {
  return (
    <section className="compose-pop" ref={panelRef} onWheel={(event) => event.stopPropagation()}>
      <form onSubmit={onSubmit} className="compose-form enhanced-panel">
        <div className="panel-head compact-panel-head">
          <div className="settings-heading">
            <strong>发布一封信</strong>
            <p>公开给所有人，或只放进自己的私密海域。</p>
          </div>
          <button type="button" className="panel-close" onClick={onClose}>
            关闭
          </button>
        </div>
        <textarea
          value={newQuote}
          onChange={(event) => onQuoteChange(event.target.value)}
          placeholder="写一封给陌生人的鼓励信……"
          rows={3}
        />
        <div className="compose-row">
          <select
            value={visibility}
            onChange={(event) => onVisibilityChange(event.target.value as "public" | "private")}
          >
            <option value="public">发布到多人模式</option>
            <option value="private">只保留给自己</option>
          </select>
          <button type="submit" disabled={loading || !newQuote.trim()}>
            发送
          </button>
        </div>
      </form>
    </section>
  );
}

type SettingsPanelProps = {
  panelRef: RefObject<HTMLElement | null>;
  activeTheme: ThemePreset;
  themePresetID: ThemePresetID;
  soundEnabled: boolean;
  reducedMotion: boolean;
  mode: PreferenceMode;
  onClose: () => void;
  onThemeChange: (value: ThemePresetID) => void;
  onToggleSound: () => void;
};

export function SettingsPanel({
  panelRef,
  activeTheme,
  themePresetID,
  soundEnabled,
  reducedMotion,
  mode,
  onClose,
  onThemeChange,
  onToggleSound,
}: SettingsPanelProps) {
  return (
    <section className="settings-pop" ref={panelRef} onWheel={(event) => event.stopPropagation()}>
      <div className="settings-shell">
        <div className="settings-main">
          <div className="panel-head">
            <div className="settings-heading">
              <strong>主题工作台</strong>
              <p>把海面、纸张和交互氛围调到你最舒服的状态。</p>
            </div>
            <button type="button" className="panel-close" onClick={onClose}>
              关闭
            </button>
          </div>

          <div className="settings-group">
            <span className="settings-label">渐变背景</span>
            <div className="theme-grid">
              {THEME_PRESETS.map((preset) => (
                <button
                  key={preset.id}
                  type="button"
                  className={preset.id === themePresetID ? "theme-card active" : "theme-card"}
                  onClick={() => onThemeChange(preset.id)}
                >
                  <span className="theme-preview" style={{ background: preset.pageBackground }} />
                  <span>{preset.label}</span>
                  <small>{preset.id === themePresetID ? "当前启用" : "点击切换"}</small>
                </button>
              ))}
            </div>
          </div>

          <div className="settings-grid">
            <div className="settings-group">
              <span className="settings-label">交互反馈</span>
              <div className="settings-toggle-list">
                <button
                  type="button"
                  className={soundEnabled ? "compose-trigger sound-active" : "compose-trigger"}
                  onClick={onToggleSound}
                >
                  {soundEnabled ? "音效已开启" : "音效已静音"}
                </button>
                <div className="settings-note">
                  <strong>动效模式</strong>
                  <span>{reducedMotion ? "跟随系统减少动画" : "完整动效已开启"}</span>
                </div>
              </div>
            </div>

            <div className="settings-group">
              <span className="settings-label">当前氛围</span>
              <div className="settings-note settings-note-strong">
                <strong>{activeTheme.label}</strong>
                <span>适合 {mode === "multi" ? "多人海域浏览" : "安静独处阅读"}</span>
              </div>
            </div>
          </div>
        </div>

        <aside className="settings-preview-card">
          <div className="settings-preview-sky" style={{ background: activeTheme.pageBackground }} />
          <div className="settings-preview-paper">
            <span className="settings-preview-stamp">信纸预览</span>
            <p>愿你在深夜读到一封信时，也能感到有人正轻轻回应你。</p>
            <div className="settings-preview-meta">
              <span>{activeTheme.label}</span>
              <span>{soundEnabled ? "音效开启" : "静音中"}</span>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}

type SimplePanelRef = {
  panelRef: RefObject<HTMLElement | null>;
  onClose: () => void;
};

export function MusicPanel({ panelRef, onClose }: SimplePanelRef) {
  return (
    <section className="music-pop" ref={panelRef} onWheel={(event) => event.stopPropagation()}>
      <div className="panel-head">
        <strong>音乐模板</strong>
        <button type="button" className="panel-close" onClick={onClose}>
          关闭
        </button>
      </div>
      <div className="music-template">
        <div className="music-cover">
          <span>Vikings</span>
          <strong>Soft Harbor</strong>
        </div>
        <div className="music-meta">
          <strong>声场模板</strong>
          <p>这里预留未来的播放控制。当前保留视觉入口，不影响阅读、评论和发布流程。</p>
        </div>
        <div className="music-controls">
          <button type="button" disabled>上一首</button>
          <button type="button" disabled>播放</button>
          <button type="button" disabled>下一首</button>
        </div>
        <div className="music-list">
          <div>夜间阅读</div>
          <div>清晨信纸</div>
          <div>安静回应</div>
        </div>
      </div>
    </section>
  );
}

type AdminPanelProps = {
  panelRef: RefObject<HTMLElement | null>;
  systemQuotesInput: string;
  keywordInput: string;
  onImport: (event: FormEvent<HTMLFormElement>) => void;
  onAddKeywords: (event: FormEvent<HTMLFormElement>) => void;
  onSystemQuotesChange: (value: string) => void;
  onKeywordChange: (value: string) => void;
};

export function AdminPanel({
  panelRef,
  systemQuotesInput,
  keywordInput,
  onImport,
  onAddKeywords,
  onSystemQuotesChange,
  onKeywordChange,
}: AdminPanelProps) {
  return (
    <section className="admin-pop" ref={panelRef} onWheel={(event) => event.stopPropagation()}>
      <form className="admin-form" onSubmit={onImport}>
        <h3>导入系统语录</h3>
        <textarea
          rows={4}
          value={systemQuotesInput}
          onChange={(event) => onSystemQuotesChange(event.target.value)}
          placeholder="每行一条系统语录"
        />
        <button type="submit">导入语录</button>
      </form>
      <form className="admin-form" onSubmit={onAddKeywords}>
        <h3>添加敏感词</h3>
        <textarea
          rows={3}
          value={keywordInput}
          onChange={(event) => onKeywordChange(event.target.value)}
          placeholder="使用逗号或换行分隔"
        />
        <button type="submit">保存关键词</button>
      </form>
    </section>
  );
}

type WelcomeGuideProps = {
  onClose: () => void;
};

export function WelcomeGuide({ onClose }: WelcomeGuideProps) {
  return (
    <section className="welcome-guide" role="dialog" aria-modal="true">
      <div className="welcome-guide-card">
        <div className="welcome-guide-head">
          <span className="guide-mark">新手说明</span>
          <button type="button" className="panel-close" onClick={onClose}>
            关闭
          </button>
        </div>
        <h2>先这样用就够了</h2>
        <div className="guide-list">
          <p>上下滑动信封切换内容，右侧可以点赞、收藏、评论。</p>
          <p>“发布信封”可以发到多人模式，也可以只发给自己。</p>
          <p>背景和音效都可以在顶部“设置”里切换。</p>
        </div>
      </div>
    </section>
  );
}

type ReaderStageProps = {
  current: FeedItem | undefined;
  mode: PreferenceMode;
  index: number;
  animPhase: string;
  animVariant: string;
  animDirection: string;
  actionFeedback: string;
  commentsOpen: boolean;
  voiceDraft: { durationSec: number } | null;
  commentsTriggerRef: RefObject<HTMLDivElement | null>;
  onLike: () => void;
  onFavorite: () => void;
  onToggleComments: () => void;
  onNext: () => void;
};

export function ReaderStage({
  current,
  mode,
  index,
  animPhase,
  animVariant,
  animDirection,
  actionFeedback,
  commentsOpen,
  voiceDraft,
  commentsTriggerRef,
  onLike,
  onFavorite,
  onToggleComments,
  onNext,
}: ReaderStageProps) {
  return (
    <section className="stage-main">
      <div className="reading-stage">
        <div className="letter-column">
          {current ? (
            <QuoteEnvelope
              current={current}
              mode={mode}
              index={index}
              animPhase={animPhase}
              animVariant={animVariant}
              animDirection={animDirection}
              actionFeedback={actionFeedback}
            />
          ) : (
            <article className="quote-envelope stage-envelope empty">
              <div className="hero-ribbon letter-ribbon">
                <span>{mode === "multi" ? "多人海域" : "私密海域"}</span>
                <strong>等待下一封靠岸</strong>
              </div>
              暂无内容，先发布一封鼓励信。
            </article>
          )}
        </div>

        <aside className="reading-side">
          <div className="reading-side-card">
            <div className="side-head">
              <span>互动</span>
              <strong>这封信</strong>
            </div>
            <div className="action-rail">
              <button
                type="button"
                className={current?.liked ? "action-icon is-liked" : "action-icon"}
                onClick={onLike}
                disabled={!current}
              >
                <span className="icon-mark">♥</span>
                <span>{current?.likeCount ?? 0}</span>
                <small>喜欢</small>
              </button>
              <button
                type="button"
                className={current?.favorited ? "action-icon is-favorited" : "action-icon"}
                onClick={onFavorite}
                disabled={!current}
              >
                <span className="icon-mark">★</span>
                <span>{current?.favoriteCount ?? 0}</span>
                <small>收藏</small>
              </button>
              <div className="comments-trigger-wrap" ref={commentsTriggerRef}>
                <button
                  type="button"
                  className={commentsOpen ? "action-icon is-commenting" : "action-icon"}
                  onClick={onToggleComments}
                  disabled={!current}
                >
                  <span className="icon-mark">💬</span>
                  <span>{current?.commentCount ?? 0}</span>
                  <small>评论</small>
                </button>
              </div>
            </div>

            <div className="side-summary">
              <span>{current?.source === "system" ? "系统信笺" : "匿名来信"}</span>
              <span>{voiceDraft ? `语音草稿 ${voiceDraft.durationSec}s` : "向下继续翻到下一封"}</span>
            </div>

            <button type="button" className="action-next" onClick={onNext} disabled={!current}>
              下一封
            </button>
          </div>
        </aside>
      </div>
    </section>
  );
}

function SavedMiniList({
  title,
  items,
  emptyText,
  activeIndex,
  limit,
  onSelectItem,
}: {
  title: string;
  items: Array<{ item: FeedItem; itemIndex: number }>;
  emptyText: string;
  activeIndex?: number;
  limit?: number;
  onSelectItem: (index: number) => void;
}) {
  const visibleItems = typeof limit === "number" ? items.slice(0, limit) : items;

  return (
    <div className="saved-mini-list">
      <div className="saved-mini-title">
        <span>{title}</span>
        <small>{items.length}</small>
      </div>
      {items.length > 0 ? (
        <div className="saved-mini-scroll">
          {visibleItems.map(({ item, itemIndex }) => (
            <button
              key={`${title}-${item.source}-${item.quoteId}`}
              type="button"
              className={activeIndex === itemIndex ? "saved-mini-item is-active" : "saved-mini-item"}
              onClick={() => onSelectItem(itemIndex)}
            >
              {getReadableQuoteContent(item.content)}
            </button>
          ))}
        </div>
      ) : (
        <p>{emptyText}</p>
      )}
    </div>
  );
}

type LibraryBoardProps = {
  items: FeedItem[];
  currentIndex: number;
  onBack: () => void;
  onSelectItem: (index: number) => void;
};

export function LibraryBoard({ items, currentIndex, onBack, onSelectItem }: LibraryBoardProps) {
  const likedItems = items
    .map((item, itemIndex) => ({ item, itemIndex }))
    .filter(({ item }) => item.liked);
  const favoritedItems = items
    .map((item, itemIndex) => ({ item, itemIndex }))
    .filter(({ item }) => item.favorited);

  return (
    <section className="library-board">
      <div className="library-board-head">
        <div>
          <span>我的</span>
          <h2>喜欢 / 收藏</h2>
        </div>
        <button type="button" className="library-back" onClick={onBack}>
          返回主页面
        </button>
      </div>
      <div className="library-board-grid">
        <LibraryColumn
          title="点赞的内容"
          items={likedItems}
          emptyText="还没有点赞的信"
          currentIndex={currentIndex}
          onSelectItem={onSelectItem}
        />
        <LibraryColumn
          title="收藏的内容"
          items={favoritedItems}
          emptyText="还没有收藏的信"
          currentIndex={currentIndex}
          onSelectItem={onSelectItem}
        />
      </div>
    </section>
  );
}

function LibraryColumn({
  title,
  items,
  emptyText,
  currentIndex,
  onSelectItem,
}: {
  title: string;
  items: Array<{ item: FeedItem; itemIndex: number }>;
  emptyText: string;
  currentIndex: number;
  onSelectItem: (index: number) => void;
}) {
  return (
    <section className="library-column">
      <div className="library-column-head">
        <strong>{title}</strong>
        <span>{items.length}</span>
      </div>
      <div className="library-column-list">
        {items.length === 0 ? <p className="library-empty">{emptyText}</p> : null}
        {items.map(({ item, itemIndex }) => (
          <button
            key={`${title}-${item.source}-${item.quoteId}`}
            type="button"
            className={currentIndex === itemIndex ? "library-card is-active" : "library-card"}
            onClick={() => onSelectItem(itemIndex)}
          >
            <span className="library-card-source">
              {item.source === "system" ? "系统信笺" : item.nickname || "匿名来信"}
            </span>
            <strong>{getReadableQuoteContent(item.content)}</strong>
            <small>{formatDisplayDate(item.createdAt)}</small>
          </button>
        ))}
      </div>
    </section>
  );
}

function QuoteEnvelope({
  current,
  mode,
  index,
  animPhase,
  animVariant,
  animDirection,
  actionFeedback,
}: {
  current: FeedItem;
  mode: PreferenceMode;
  index: number;
  animPhase: string;
  animVariant: string;
  animDirection: string;
  actionFeedback: string;
}) {
  const readableContent = getReadableQuoteContent(current.content);
  const isOriginalContent = readableContent === current.content.trim();

  return (
    <article
      className={`quote-envelope stage-envelope phase-${animPhase} variant-${animVariant} dir-${animDirection} ${actionFeedback ? `feedback-${actionFeedback}` : ""}`}
      key={`${current.source}-${current.quoteId}-${index}`}
    >
      <div className="paper-stack" aria-hidden="true">
        <span className="paper-sheet paper-sheet-back" />
        <span className="paper-sheet paper-sheet-mid" />
        <span className="paper-sheet paper-sheet-front" />
      </div>
      <div className="paper-fold paper-fold-left" aria-hidden="true" />
      <div className="paper-fold paper-fold-right" aria-hidden="true" />
      <div className="paper-grain" aria-hidden="true" />
      <div className="envelope-stamp">
        {current.source === "system" ? "系统信笺" : "匿名来信"}
      </div>
      <div className="hero-ribbon letter-ribbon">
        <span>{mode === "multi" ? "多人海域" : "私密海域"}</span>
        <strong>今日海面适合慢慢拆信</strong>
      </div>
      <div className="letter-head">
        <span className="letter-kicker">Vikings Letter</span>
        <span className="letter-divider" />
      </div>
      <p className={isOriginalContent ? "quote-content" : "quote-content quote-content-muted"}>
        {readableContent}
      </p>
      <div className="quote-footer">
        <p className="quote-meta">
          {current.source === "system" ? "系统语录" : current.nickname || "匿名"}
        </p>
        <span>{formatDisplayDate(current.createdAt)}</span>
      </div>
      <div className="quote-stat-row" aria-label="当前信封数据">
        <span>{current.likeCount} 喜欢</span>
        <span>{current.favoriteCount} 收藏</span>
        <span>{current.commentCount} 评论</span>
      </div>
    </article>
  );
}

type CommentsPanelProps = {
  panelRef: RefObject<HTMLElement | null>;
  listRef: RefObject<HTMLDivElement | null>;
  user: AuthUser;
  commentsOpen: boolean;
  commentsLoading: boolean;
  commentsLoadingMore: boolean;
  comments: QuoteComment[];
  commentText: string;
  voiceDraft: unknown;
  recording: boolean;
  loading: boolean;
  current: FeedItem | undefined;
  onClose: () => void;
  onScroll: () => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onCommentTextChange: (value: string) => void;
  onClearVoiceDraft: () => void;
  onStartRecord: () => void;
  onStopRecord: () => void;
  onLikeComment: (commentId: number) => void;
};

export function CommentsPanel({
  panelRef,
  listRef,
  user,
  commentsOpen,
  commentsLoading,
  commentsLoadingMore,
  comments,
  commentText,
  voiceDraft,
  recording,
  loading,
  current,
  onClose,
  onScroll,
  onSubmit,
  onCommentTextChange,
  onClearVoiceDraft,
  onStartRecord,
  onStopRecord,
  onLikeComment,
}: CommentsPanelProps) {
  return (
    <section
      ref={panelRef}
      className={commentsOpen ? "comments-panel is-open" : "comments-panel"}
      onWheel={(event) => event.stopPropagation()}
    >
      <div className="comments-head">
        <div className="comments-title">
          <strong>评论</strong>
          <p>{current ? `${current.commentCount} 条回应` : "选择一封信后查看回应"}</p>
        </div>
        <button type="button" className="panel-close" onClick={onClose}>
          收起
        </button>
      </div>

      <div
        className="comments-list"
        ref={listRef}
        onScroll={onScroll}
        onWheel={(event) => event.stopPropagation()}
      >
        {commentsLoading ? <p className="comments-empty">评论加载中……</p> : null}
        {!commentsLoading && comments.length === 0 ? (
          <p className="comments-empty">还没有评论，留下第一句回应。</p>
        ) : null}
        {comments.map((comment) => (
          <article
            className={comment.userId === user.id ? "comment-card is-self" : "comment-card"}
            key={comment.id}
          >
            <div className="comment-top">
              <div className="comment-avatar" aria-hidden="true">
                {getDisplayInitial(comment.nickname)}
              </div>
              <div className="comment-author">
                <strong>{comment.nickname}</strong>
                <small>{comment.userId === user.id ? "我的回应" : "来信回应"}</small>
              </div>
              <span>{new Date(comment.updatedAt).toLocaleString("zh-CN")}</span>
            </div>
            {comment.text ? <p className="comment-text">{comment.text}</p> : null}
            {comment.voiceUrl ? <audio controls preload="none" src={comment.voiceUrl} /> : null}
            <div className="comment-actions">
              <button
                type="button"
                className={comment.liked ? "mini-action is-liked" : "mini-action"}
                onClick={() => onLikeComment(comment.id)}
              >
                ♥ {comment.likeCount}
              </button>
            </div>
          </article>
        ))}
        {commentsLoadingMore ? <p className="comments-empty">正在加载更多评论……</p> : null}
      </div>

      <form className="comment-dock" onSubmit={onSubmit}>
        <div className="comment-composer">
          <div className="comment-avatar composer-avatar" aria-hidden="true">
            {getDisplayInitial(user.nickname)}
          </div>
          <textarea
            placeholder="写下评论，或者先录一段语音……"
            value={commentText}
            onChange={(event) => {
              onCommentTextChange(event.target.value);
              if (voiceDraft) {
                onClearVoiceDraft();
              }
            }}
            rows={3}
          />
        </div>
        <div className="comment-toolbar">
          {recording ? (
            <button type="button" className="ghost compact-ghost" onClick={onStopRecord}>
              停止录音
            </button>
          ) : (
            <button
              type="button"
              className="ghost compact-ghost"
              onClick={onStartRecord}
              disabled={!current || loading}
            >
              录语音
            </button>
          )}
          <button type="submit" disabled={!current || (!commentText.trim() && !voiceDraft)}>
            {voiceDraft ? "发送语音评论" : "发送评论"}
          </button>
        </div>
      </form>
    </section>
  );
}

type ReportControlProps = {
  wrapRef: RefObject<HTMLDivElement | null>;
  reportOpen: boolean;
  reportReason: string;
  onToggle: () => void;
  onReasonChange: (value: string) => void;
  onSubmit: () => void;
};

export function ReportControl({
  wrapRef,
  reportOpen,
  reportReason,
  onToggle,
  onReasonChange,
  onSubmit,
}: ReportControlProps) {
  return (
    <div ref={wrapRef} className={reportOpen ? "report-fab is-open" : "report-fab"}>
      <button type="button" className="report-toggle" onClick={onToggle}>
        {reportOpen ? "收起举报" : "举报"}
      </button>
      {reportOpen ? (
        <div className="report-panel">
          <input
            placeholder="举报原因……"
            value={reportReason}
            onChange={(event) => onReasonChange(event.target.value)}
          />
          <button type="button" className="ghost action-ghost" onClick={onSubmit}>
            提交
          </button>
        </div>
      ) : null}
    </div>
  );
}
