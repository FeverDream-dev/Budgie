import { useWorkloads } from "../hooks/useCluster";
import { Card, LoadingSpinner } from "../components/UI";

export function Workloads() {
  const { workloads, loading } = useWorkloads();

  if (loading) return <LoadingSpinner />;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-slate-800">Workloads</h1>
        <span className="text-sm text-slate-500">{workloads.length} workload{workloads.length !== 1 ? "s" : ""}</span>
      </div>

      {workloads.length === 0 ? (
        <Card>
          <div className="text-center py-8 text-slate-500">
            No workloads deployed yet. Use <code className="bg-slate-100 px-1.5 py-0.5 rounded text-sm">budgie deploy app.yaml</code> to deploy one.
          </div>
        </Card>
      ) : (
        <div className="space-y-4">
          {workloads.map((wl) => (
            <Card key={wl.app}>
              <div className="flex items-center justify-between mb-3">
                <h3 className="text-lg font-semibold text-slate-800">{wl.app}</h3>
                <span className="text-xs bg-budgie-50 text-budgie-700 px-2 py-1 rounded-full font-medium">
                  {wl.storage_mode}
                </span>
              </div>
              <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                <div>
                  <span className="text-slate-500">Image</span>
                  <div className="font-mono text-xs text-slate-700 mt-0.5">{wl.image}</div>
                </div>
                <div>
                  <span className="text-slate-500">Replicas</span>
                  <div className="text-slate-700 mt-0.5">{wl.replicas}</div>
                </div>
                <div>
                  <span className="text-slate-500">Restart Policy</span>
                  <div className="text-slate-700 mt-0.5">{wl.restart_policy}</div>
                </div>
                <div>
                  <span className="text-slate-500">Failover Priority</span>
                  <div className="text-slate-700 mt-0.5">{wl.failover_priority}</div>
                </div>
              </div>
              {wl.ports.length > 0 && (
                <div className="mt-3 pt-3 border-t border-slate-100">
                  <span className="text-xs text-slate-500">Ports</span>
                  <div className="flex flex-wrap gap-2 mt-1">
                    {wl.ports.map((p, i) => (
                      <span key={i} className="text-xs font-mono bg-slate-100 px-2 py-1 rounded">
                        {p.host_addr || "*"}:{p.host_port} -&gt; {p.container_port}/{p.protocol || "tcp"}
                      </span>
                    ))}
                  </div>
                </div>
              )}
              {wl.volumes.length > 0 && (
                <div className="mt-3 pt-3 border-t border-slate-100">
                  <span className="text-xs text-slate-500">Volumes</span>
                  <div className="flex flex-wrap gap-2 mt-1">
                    {wl.volumes.map((v, i) => (
                      <span key={i} className="text-xs font-mono bg-slate-100 px-2 py-1 rounded">
                        {v.host_path} -&gt; {v.container_path} ({v.mode})
                      </span>
                    ))}
                  </div>
                </div>
              )}
              {wl.healthcheck && (
                <div className="mt-3 pt-3 border-t border-slate-100">
                  <span className="text-xs text-slate-500">Health Check</span>
                  <div className="text-xs text-slate-700 mt-0.5">
                    {wl.healthcheck.type}://localhost:{wl.healthcheck.port || "?"}
                    {wl.healthcheck.path || "/"} (every {wl.healthcheck.interval || "10s"})
                  </div>
                </div>
              )}
              {wl.resources?.limits && (
                <div className="mt-3 pt-3 border-t border-slate-100">
                  <span className="text-xs text-slate-500">Resource Limits</span>
                  <div className="flex gap-4 mt-1 text-xs text-slate-700">
                    {wl.resources.limits.cpu && <span>CPU: {wl.resources.limits.cpu}</span>}
                    {wl.resources.limits.memory && <span>Memory: {wl.resources.limits.memory}</span>}
                  </div>
                </div>
              )}
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
