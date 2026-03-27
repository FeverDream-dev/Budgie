import { useEvents } from "../hooks/useCluster";
import { SeverityBadge, timeAgo } from "../components/UI";

export function Events() {
  const events = useEvents(100);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-slate-800">Events</h1>
        <span className="text-sm text-slate-500">Live event stream</span>
      </div>

      {events.length === 0 ? (
        <div className="bg-white rounded-lg border border-slate-200 p-8 text-center text-slate-500">
          No events yet. Events will appear here as Budgie operates.
        </div>
      ) : (
        <div className="bg-white rounded-lg border border-slate-200 overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="bg-slate-50 border-b border-slate-200">
                  <th className="text-left py-2 px-4 text-slate-500 font-medium">Time</th>
                  <th className="text-left py-2 px-4 text-slate-500 font-medium">Severity</th>
                  <th className="text-left py-2 px-4 text-slate-500 font-medium">Type</th>
                  <th className="text-left py-2 px-4 text-slate-500 font-medium">Source</th>
                  <th className="text-left py-2 px-4 text-slate-500 font-medium">Message</th>
                </tr>
              </thead>
              <tbody>
                {events.map((event) => (
                  <tr key={event.id} className="border-b border-slate-100 hover:bg-slate-50">
                    <td className="py-2 px-4 text-slate-500 text-xs whitespace-nowrap font-mono">
                      {timeAgo(event.timestamp)}
                    </td>
                    <td className="py-2 px-4">
                      <SeverityBadge severity={event.severity} />
                    </td>
                    <td className="py-2 px-4 text-xs font-mono text-slate-600">{event.type}</td>
                    <td className="py-2 px-4 text-xs text-slate-600">{event.source}</td>
                    <td className="py-2 px-4 text-slate-700">{event.message}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
