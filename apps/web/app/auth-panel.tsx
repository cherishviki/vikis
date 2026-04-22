"use client";

import { FormEvent, useEffect, useState } from "react";

import { fetchCurrentUser, postAuth, type User } from "../lib/api";

const TOKEN_KEY = "vikings_token";

type Mode = "login" | "register";

export function AuthPanel() {
  const [mode, setMode] = useState<Mode>("register");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [token, setToken] = useState("");
  const [user, setUser] = useState<User | null>(null);
  const [message, setMessage] = useState("请先注册一个测试账号。");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    const storedToken = window.localStorage.getItem(TOKEN_KEY);
    if (!storedToken) {
      return;
    }

    setToken(storedToken);
    fetchCurrentUser(storedToken)
      .then((currentUser) => {
        setUser(currentUser);
        setMessage(`已登录：${currentUser.name}`);
      })
      .catch(() => {
        window.localStorage.removeItem(TOKEN_KEY);
        setToken("");
      });
  }, []);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    setMessage(mode === "register" ? "正在创建账号..." : "正在登录...");

    try {
      const result = await postAuth(
        mode === "register" ? "/api/auth/register" : "/api/auth/login",
        {
          name: mode === "register" ? name : undefined,
          email,
          password,
        },
      );

      window.localStorage.setItem(TOKEN_KEY, result.token);
      setToken(result.token);
      setUser(result.user);
      setMessage(
        mode === "register"
          ? `注册成功，欢迎 ${result.user.name}`
          : `登录成功，欢迎回来 ${result.user.name}`,
      );
      setPassword("");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "请求失败");
    } finally {
      setSubmitting(false);
    }
  }

  function handleLogout() {
    window.localStorage.removeItem(TOKEN_KEY);
    setToken("");
    setUser(null);
    setMessage("已退出本地会话。");
  }

  return (
    <section className="auth-shell">
      <div className="auth-header">
        <div>
          <span className="eyebrow">Auth Starter</span>
          <h2>最小用户系统</h2>
        </div>
        <div className="tabs">
          <button
            className={mode === "register" ? "tab is-active" : "tab"}
            onClick={() => setMode("register")}
            type="button"
          >
            注册
          </button>
          <button
            className={mode === "login" ? "tab is-active" : "tab"}
            onClick={() => setMode("login")}
            type="button"
          >
            登录
          </button>
        </div>
      </div>

      <div className="auth-grid">
        <form className="auth-form" onSubmit={handleSubmit}>
          {mode === "register" ? (
            <label>
              <span>昵称</span>
              <input
                onChange={(event) => setName(event.target.value)}
                placeholder="例如 Astrid"
                required
                value={name}
              />
            </label>
          ) : null}

          <label>
            <span>邮箱</span>
            <input
              onChange={(event) => setEmail(event.target.value)}
              placeholder="name@example.com"
              required
              type="email"
              value={email}
            />
          </label>

          <label>
            <span>密码</span>
            <input
              minLength={8}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="至少 8 位"
              required
              type="password"
              value={password}
            />
          </label>

          <button className="primary-button" disabled={submitting} type="submit">
            {submitting ? "提交中..." : mode === "register" ? "创建账号" : "登录"}
          </button>
        </form>

        <aside className="auth-card">
          <strong>当前状态</strong>
          <p>{message}</p>
          {user ? (
            <>
              <div className="user-row">ID: {user.id}</div>
              <div className="user-row">昵称: {user.name}</div>
              <div className="user-row">邮箱: {user.email}</div>
              <div className="user-row token-row">Token: {token.slice(0, 16)}...</div>
              <button className="ghost-button" onClick={handleLogout} type="button">
                清除本地会话
              </button>
            </>
          ) : (
            <div className="user-row">未登录</div>
          )}
        </aside>
      </div>
    </section>
  );
}
