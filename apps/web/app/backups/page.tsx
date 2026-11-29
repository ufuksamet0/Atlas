import { getJSON, when, type Backup } from "../../lib/api";
import { Badge, Empty, ErrorPanel } from "../components/ui";
import RestoreForm from "./restore-form";

export const dynamic = "force-dynamic";

export default async function BackupsPage() {
  const backups = await getJSON<{ data: Backup[] }>("/backups");
  const list = backups.data?.data ?? [];
  const latest = list[0];

  return (
    <>
      <h1>Backups</h1>
      <p className="lede">
        A backup captures an environment&apos;s release metadata. Restores always go to a new directory and are
        verified before they are reported as complete — never over a live target.
      </p>

      {backups.error && <ErrorPanel title="Backups unavailable" detail={backups.error.detail} />}

      {list.length === 0 ? (
        <Empty>No backups yet. POST /backups with an env_id to create one.</Empty>
      ) : (
        <table>
          <caption>Newest first. Verified restores prove the archive can be read back.</caption>
          <thead>
            <tr>
              <th scope="col">Backup</th>
              <th scope="col">Environment</th>
              <th scope="col">Status</th>
              <th scope="col">Created</th>
            </tr>
          </thead>
          <tbody>
            {list.map((b) => (
              <tr key={b.id}>
                <td className="mono">{b.id}</td>
                <td className="mono">{b.env_id}</td>
                <td><Badge value={b.status || "completed"} /></td>
                <td className="mono">{when(b.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {latest && <div style={{ marginTop: 24 }}><RestoreForm backupId={latest.id} /></div>}
    </>
  );
}
