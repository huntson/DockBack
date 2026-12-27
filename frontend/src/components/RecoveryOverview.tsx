import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api, fmtBytes, type Node } from "../api";

export default function RecoveryOverview({nodes}: {nodes: Node[]}) {
  const [data, setData] = useState<Awaited<ReturnType<typeof api.recoveryOverview>>>();
  const [error, setError] = useState(false);
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    let active = true;
    async function load() {
      try {
        const next = await api.recoveryOverview();
        if (active) { setData(next); setError(false); }
      } catch { if (active) setError(true); }
    }
    void load();
    return () => { active = false; };
  }, [refresh]);
  if (!data && !error) return null;
  return <section className="mb-5 rounded-lg border border-outline-variant bg-surface-low p-4 text-sm">
    <div className="flex items-center justify-between gap-3">
      <h2 className="font-semibold">Backup coverage · All servers</h2>
      <button className="text-xs text-primary" onClick={() => setRefresh(x => x + 1)}>Refresh coverage</button>
    </div>
    {error ? <p className="mt-2 text-warning">Could not read the backup catalog.</p> : data && <>
      <div className="my-3 grid grid-cols-2 gap-3 lg:grid-cols-4">
        {[
          ["Latest selections", fmtBytes(data.selected)],
          ["Local archives", fmtBytes(data.local)],
          ["Remote archives", fmtBytes(data.external)],
          ["Targets with a passing latest drill", data.drilled + " / " + data.targets],
        ].map(([label,value]) => <div key={label}><div className="text-xs text-on-surface-variant">{label}</div><strong className="text-lg tabular-nums">{value}</strong></div>)}
      </div>
      <p className="text-xs text-on-surface-variant">Selection sizes use the latest successful backup per target and can overlap. {data.unknown} unmeasured. Archive sizes count all cataloged copies before filesystem overhead or deduplication.</p>
      <div className="my-2 flex flex-wrap gap-3 text-xs text-primary">
        <Link to="/settings?tab=security">Automatic restore drills {data.drill_days ? "every " + data.drill_days + " days" : "off"} · Configure</Link>
        <Link to="/backups/mounts">{data.excluded} explicit mount exclusions · Review</Link>
      </div>
      <details>
        <summary className={"cursor-pointer font-medium " + (data.issues.length ? "text-warning" : "")}>{data.issues.length} items to review</summary>
        <ul className="mt-2 max-h-80 divide-y divide-outline-variant overflow-auto">
          {data.issues.map((issue,i) => <li key={issue.id + ":" + i} className="flex flex-wrap justify-between gap-2 py-2">
            <span><b>{nodes.find(n => n.id === issue.node)?.name || issue.node} / {issue.target}</b> · {issue.action}</span>
            <Link className="text-primary" to={issue.route === "mounts" ? "/backups/mounts?node=" + encodeURIComponent(issue.node) : "/backups?node=" + encodeURIComponent(issue.node) + "&open=" + encodeURIComponent(issue.id)}>{issue.route === "mounts" ? "Review mounts" : "Open backup"}</Link>
          </li>)}
        </ul>
      </details>
    </>}
  </section>;
}
