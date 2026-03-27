import { useNodes } from "../hooks/useCluster";
import { Card, StatusBadge, LoadingSpinner } from "../components/UI";

export function Nodes() {
  const { nodes, loading } = useNodes();

  if (loading) return <LoadingSpinner />;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-slate-800">Nodes</h1>
        <span className="text-sm text-slate-500">{nodes.length} member{nodes.length !== 1 ? "s" : ""}</span>
      </div>

      {nodes.length === 0 ? (
        <Card>
          <div className="text-center py-8 text-slate-500">
            No cluster members yet. Start Budgie on other machines to see them here.
          </div>
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {nodes.map((node) => (
            <Card key={node.id}>
              <div className="flex items-center justify-between mb-3">
                <h3 className="font-semibold text-slate-800">{node.hostname}</h3>
                <StatusBadge status={node.status} />
              </div>
              <div className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <span className="text-slate-500">ID</span>
                  <span className="font-mono text-slate-700 text-xs">{node.id.slice(0, 12)}...</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-slate-500">OS</span>
                  <span className="text-slate-700">{node.os}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-slate-500">Architecture</span>
                  <span className="text-slate-700">{node.arch}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-slate-500">Version</span>
                  <span className="text-slate-700">{node.version}</span>
                </div>
                {node.addresses.length > 0 && (
                  <div>
                    <span className="text-slate-500">Addresses</span>
                    <div className="mt-1 flex flex-wrap gap-1">
                      {node.addresses.map((addr) => (
                        <span key={addr} className="font-mono text-xs bg-slate-100 px-1.5 py-0.5 rounded">
                          {addr}
                        </span>
                      ))}
                    </div>
                  </div>
                )}
                <div className="flex justify-between">
                  <span className="text-slate-500">Share Compute</span>
                  <span className={node.share_compute ? "text-green-600" : "text-slate-400"}>
                    {node.share_compute ? "Yes" : "No"}
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-slate-500">Share Storage</span>
                  <span className={node.share_storage ? "text-green-600" : "text-slate-400"}>
                    {node.share_storage ? "Yes" : "No"}
                  </span>
                </div>
                {node.labels && Object.keys(node.labels).length > 0 && (
                  <div>
                    <span className="text-slate-500">Labels</span>
                    <div className="mt-1 flex flex-wrap gap-1">
                      {Object.entries(node.labels).map(([k, v]) => (
                        <span key={k} className="text-xs bg-blue-50 text-blue-700 px-1.5 py-0.5 rounded">
                          {k}={v}
                        </span>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
