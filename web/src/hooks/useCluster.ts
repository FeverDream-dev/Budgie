import { useState, useEffect, useCallback } from "react";
import { api } from "../api/client";
import { subscribeEvents } from "../api/client";
import type { ClusterStatus, Event, Workload, Node } from "../api/types";

export function useClusterStatus() {
  const [status, setStatus] = useState<ClusterStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    try {
      const s = await api.getStatus();
      setStatus(s);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch status");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 5000);
    return () => clearInterval(interval);
  }, [refresh]);

  return { status, loading, error, refresh };
}

export function useNodes() {
  const [nodes, setNodes] = useState<Node[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const n = await api.getNodes();
      setNodes(n);
    } catch {
      // ignore
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 5000);
    return () => clearInterval(interval);
  }, [refresh]);

  return { nodes, loading, refresh };
}

export function useWorkloads() {
  const [workloads, setWorkloads] = useState<Workload[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const w = await api.getWorkloads();
      setWorkloads(w);
    } catch {
      // ignore
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 5000);
    return () => clearInterval(interval);
  }, [refresh]);

  return { workloads, loading, refresh };
}

export function useEvents(limit = 50) {
  const [events, setEvents] = useState<Event[]>([]);

  useEffect(() => {
    const load = async () => {
      try {
        const e = await api.getEvents();
        setEvents(e.slice(0, limit));
      } catch {
        // ignore
      }
    };
    load();

    const unsubscribe = subscribeEvents((event: Event) => {
      setEvents((prev) => [event, ...prev].slice(0, limit));
    });

    return () => {
      unsubscribe();
    };
  }, [limit]);

  return events;
}
