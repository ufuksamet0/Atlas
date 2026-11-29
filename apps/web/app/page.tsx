import Link from "next/link";
import { getJSON, mb, when, type NodeView } from "../lib/api";
import { Badge, Empty, ErrorPanel } from "./components/ui";

export const dynamic = "force-dynamic";

type Metrics = { nodes: number; builds: number; deployments: number; releases: number; backups: number; services: number };

export default async function FleetPage() {
  const [nodes, metrics] = await Promise.all([
    getJSON<{ data: NodeView[] }>("/nodes"),
    getJSON<Metrics>("/metrics"),
  ]);

  const list = nodes.data?.data ?? [];
  const healthy = list.filter((n) => n.healthy === "healthy").length;
  const m = metrics.data;

  return (
    <>
      <h1>Fleet overview</h1>
      <p className="lede">
        Self-hosted deployment control plane. Nodes enroll with a one-time token, builds produce immutable
        digests, and a release only takes traffic after its readiness probe passes.
      </p>

      {nodes.error && <ErrorPanel title="Nodes unavailable" detail={nodes.error.detail} />}
      {metrics.error && <ErrorPanel title="Metrics unavailable" detail={metrics.error.detail} />}

      <div className="cards">
        <div className="card">
          <span className="k">Nodes healthy</span>
          <span className="v">{list.length ? `${healthy}/${list.length}` : "—"}</span>
        </div>
        <div className="card">
          <span className="k">Active releases</span>
          <span className="v">{m ? m.releases : "—"}</span>
        </div>
        <div className="card">
          <span className="k">Deployments</span>
          <span className="v">{m ? m.deployments : "—"}</span>
        </div>
        <div className="card">
          <span className="k">Builds</span>
          <span className="v">{m ? m.builds : "—"}</span>
        </div>
      </div>

      <h2>Nodes</h2>
      {list.length === 0 ? (
        <Empty>No nodes enrolled yet. Enroll one with POST /nodes/enroll, then claim it with the one-time token.</Empty>
      ) : (
        <table>
          <caption>Capacity is reported by the node heartbeat; free = capacity − reserved by active releases.</caption>
          <thead>
            <tr>
              <th scope="col">Node</th>
              <th scope="col">Status</th>
              <th scope="col">Health</th>
              <th scope="col">CPU free</th>
              <th scope="col">RAM free</th>
            </tr>
          </thead>
          <tbody>
            {list.map((n) => (
              <tr key={n.id}>
                <td>
                  {n.name}
                  <div className="mono" style={{ color: "var(--muted)" }}>{n.id}</div>
                </td>
                <td><Badge value={n.status} /></td>
                <td><Badge value={n.healthy} /></td>
                <td className="mono">
                  {n.free.cpu_mcores} / {n.capacity.cpu_mcores} mCPU
                </td>
                <td className="mono">
                  {mb(n.free.ram_mb)} / {mb(n.capacity.ram_mb)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <h2>Next steps</h2>
      <div className="panel">
        <p style={{ margin: 0 }}>
          Deployment history and rollback live in <Link href="/deployments">Deployments</Link> (needs an API key with the
          <span className="mono"> manage </span> scope). Domains and Traefik routes are in{" "}
          <Link href="/domains">Domains</Link>; backup and restore are in <Link href="/backups">Backups</Link>.
          {m ? ` Last activity: ${m.backups} ${m.backups === 1 ? "backup" : "backups"}, ${m.services} managed ${m.services === 1 ? "service" : "services"}.` : ""}
        </p>
      </div>
      <p className="hint">Rendered {when(new Date().toISOString())} from {process.env.NEXT_PUBLIC_API || "http://localhost:8090"}.</p>
    </>
  );
}
