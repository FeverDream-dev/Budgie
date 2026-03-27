import type { ClusterStatus, Event, Node, NodeResources, Workload } from "./types";

const BASE = "/api/v1";

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error((body as Record<string, string>).message || `HTTP ${res.status}`);
  }
  return res.json();
}

export const api = {
  getStatus: () => request<ClusterStatus>("/status"),
  getNodes: () => request<Node[]>("/nodes"),
  getNode: () =>
    request<{ node: Node; resources: NodeResources }>("/nodes/local"),
  getWorkloads: () => request<Workload[]>("/workloads"),
  getWorkload: (app: string) => request<Workload>(`/workloads/${app}`),
  createWorkload: (wl: Workload) =>
    request<Workload>("/workloads", {
      method: "POST",
      body: JSON.stringify(wl),
    }),
  deleteWorkload: (app: string) =>
    request<{ status: string }>(`/workloads/${app}`, { method: "DELETE" }),
  getEvents: () => request<Event[]>("/events"),
  getConfig: () => request<Record<string, unknown>>("/config"),
  getVersion: () =>
    request<{ version: string; git_commit: string; build_date: string }>("/version"),
};

export function subscribeEvents(onEvent: (event: Event) => void): () => void {
  const es = new EventSource(`${BASE}/events`);
  es.onmessage = (e: MessageEvent) => {
    try {
      onEvent(JSON.parse(e.data));
    } catch {
      // ignore parse errors
    }
  };
  return () => es.close();
}
