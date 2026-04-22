import { AuthPanel } from "./auth-panel";
import { fetchHealth } from "../lib/api";

export const dynamic = "force-dynamic";

export default async function HomePage() {
  const { data, error } = await fetchHealth();

  return (
    <main className="page-shell">
      <section className="panel">
        <div className="hero">
          <span className="eyebrow">Vikings Reboot</span>
          <h1>只保留最小骨架，重新开始。</h1>
          <p>
            当前版本只保留 Next.js 前端、Go API、Python 脚本、MySQL 和
            Redis。页面直接展示后端健康检查结果，方便确认本地开发环境是否已跑通。
          </p>
        </div>

        <div className="status-grid">
          <article className="card">
            <strong>整体状态</strong>
            <span className={data ? "status-ok" : "status-fail"}>
              {data ? data.status : "unavailable"}
            </span>
          </article>

          <article className="card">
            <strong>MySQL</strong>
            <span className={data?.checks.mysql.ok ? "status-ok" : "status-fail"}>
              {data?.checks.mysql.message ?? error ?? "No response"}
            </span>
          </article>

          <article className="card">
            <strong>Redis</strong>
            <span className={data?.checks.redis.ok ? "status-ok" : "status-fail"}>
              {data?.checks.redis.message ?? error ?? "No response"}
            </span>
          </article>
        </div>

        <div className="meta">
          <div>前端默认端口：3000</div>
          <div>后端默认端口：8080</div>
          <div>接口：GET /api/health</div>
        </div>
      </section>

      <AuthPanel />
    </main>
  );
}
