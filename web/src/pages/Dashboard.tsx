import { useClusterStatus, useWorkloads, useNodes } from "../hooks/useCluster";
import { Card, LoadingSpinner, ErrorMessage, Percentage, formatBytes } from "../components/UI";

export function Dashboard() {
  const { status, loading, error } = useClusterStatus();
  const { workloads } = useWorkloads();
  const { nodes } = useNodes();

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;

  const res = status?.resources;
  const healthyNodes = nodes.filter((n) => n.status === "healthy").length;
  const runningWorkloads = workloads.length;

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-slate-800">Dashboard</h1>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <div className="text-sm text-slate-500">Cluster Members</div>
          <div className="text-3xl font-bold text-slate-800 mt-1">{nodes.length}</div>
          <div className="text-xs text-green-600 mt-1">{healthyNodes} healthy</div>
        </Card>
        <Card>
          <div className="text-sm text-slate-500">Workloads</div>
          <div className="text-3xl font-bold text-slate-800 mt-1">{runningWorkloads}</div>
          <div className="text-xs text-slate-400 mt-1">managed by Budgie</div>
        </Card>
        <Card>
          <div className="text-sm text-slate-500">Node</div>
          <div className="text-lg font-bold text-slate-800 mt-1 truncate">
            {status?.node?.hostname || "unknown"}
          </div>
          <div className="text-xs text-slate-400 mt-1">{status?.node?.os}</div>
        </Card>
        <Card>
          <div className="text-sm text-slate-500">Version</div>
          <div className="text-lg font-bold text-slate-800 mt-1">{status?.version}</div>
          <div className="text-xs text-slate-400 mt-1">commit: {status?.node?.version}</div>
        </Card>
      </div>

      {res && (
        <Card>
          <h2 className="text-lg font-semibold text-slate-700 mb-4">Resource Usage</h2>
          <div className="space-y-3">
            <div>
              <div className="flex justify-between text-sm mb-1">
                <span className="text-slate-600">CPU</span>
                <span className="text-slate-500">{res.cpu_usage.toFixed(1)}%</span>
              </div>
              <Percentage value={res.cpu_usage} max={100} />
            </div>
            <div>
              <div className="flex justify-between text-sm mb-1">
                <span className="text-slate-600">Memory</span>
                <span className="text-slate-500">
                  {formatBytes(res.memory_total - res.memory_available)} / {formatBytes(res.memory_total)}
                </span>
              </div>
              <Percentage value={res.memory_total - res.memory_available} max={res.memory_total} />
            </div>
            <div>
              <div className="flex justify-between text-sm mb-1">
                <span className="text-slate-600">Disk</span>
                <span className="text-slate-500">
                  {formatBytes(res.disk_total - res.disk_available)} / {formatBytes(res.disk_total)}
                </span>
              </div>
              <Percentage value={res.disk_total - res.disk_available} max={res.disk_total} />
            </div>
          </div>
        </Card>
      )}

      {workloads.length > 0 && (
        <Card>
          <h2 className="text-lg font-semibold text-slate-700 mb-4">Workloads</h2>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-200">
                  <th className="text-left py-2 px-3 text-slate-500 font-medium">App</th>
                  <th className="text-left py-2 px-3 text-slate-500 font-medium">Image</th>
                  <th className="text-left py-2 px-3 text-slate-500 font-medium">Replicas</th>
                  <th className="text-left py-2 px-3 text-slate-500 font-medium">Storage</th>
                  <th className="text-left py-2 px-3 text-slate-500 font-medium">Priority</th>
                </tr>
              </thead>
              <tbody>
                {workloads.map((wl) => (
                  <tr key={wl.app} className="border-b border-slate-100">
                    <td className="py-2 px-3 font-medium text-slate-800">{wl.app}</td>
                    <td className="py-2 px-3 text-slate-600 font-mono text-xs">{wl.image}</td>
                    <td className="py-2 px-3 text-slate-600">{wl.replicas}</td>
                    <td className="py-2 px-3 text-slate-600">{wl.storage_mode}</td>
                    <td className="py-2 px-3 text-slate-600">{wl.failover_priority}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}
    </div>
  );
}
