import { getJSON, type Domain, type Route } from "../../lib/api";
import { Badge, Empty, ErrorPanel } from "../components/ui";

export const dynamic = "force-dynamic";

export default async function DomainsPage() {
  const [domains, routes] = await Promise.all([
    getJSON<{ data: Domain[] }>("/domains"),
    getJSON<{ data: Route[] }>("/routes"),
  ]);
  const dlist = domains.data?.data ?? [];
  const rlist = routes.data?.data ?? [];

  return (
    <>
      <h1>Domains &amp; routes</h1>
      <p className="lede">
        A verified domain becomes a route in the edge proxy. Routes are written from the release table, so a rollback
        moves traffic without touching the proxy by hand.
      </p>

      {domains.error && <ErrorPanel title="Domains unavailable" detail={domains.error.detail} />}
      {routes.error && <ErrorPanel title="Routes unavailable" detail={routes.error.detail} />}

      <h2>Domains</h2>
      {dlist.length === 0 ? (
        <Empty>No domains yet. POST /domains with a hostname, then POST /domains/&#123;id&#125;/verify.</Empty>
      ) : (
        <table>
          <caption>Ownership is proven by a DNS TXT record before a domain can receive traffic.</caption>
          <thead>
            <tr>
              <th scope="col">Hostname</th>
              <th scope="col">Status</th>
              <th scope="col">Method</th>
            </tr>
          </thead>
          <tbody>
            {dlist.map((d) => (
              <tr key={d.id}>
                <td>{d.name}</td>
                <td><Badge value={d.status} /></td>
                <td className="mono">{d.method || "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <h2>Routes</h2>
      {rlist.length === 0 ? (
        <Empty>No routes yet. A route is created when a verified domain points at a live environment.</Empty>
      ) : (
        <table>
          <caption>Exported to the edge proxy file provider (GET /routes/export).</caption>
          <thead>
            <tr>
              <th scope="col">Host</th>
              <th scope="col">Target</th>
              <th scope="col">Environment</th>
            </tr>
          </thead>
          <tbody>
            {rlist.map((r) => (
              <tr key={r.id}>
                <td>{r.host || "—"}</td>
                <td className="mono">{r.target || "no live release"}</td>
                <td className="mono">{r.env_id}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}
