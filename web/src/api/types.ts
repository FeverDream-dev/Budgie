export interface Node {
  id: string;
  hostname: string;
  os: string;
  arch: string;
  addresses: string[];
  version: string;
  status: string;
  labels: Record<string, string>;
  capabilities: string[];
  share_compute: boolean;
  share_storage: boolean;
  max_workloads: number;
  last_heartbeat: string;
  joined_at: string;
}

export interface NodeResources {
  cpu_cores: number;
  cpu_usage: number;
  memory_total: number;
  memory_available: number;
  memory_usage: number;
  disk_total: number;
  disk_available: number;
  disk_usage: number;
  workload_count: number;
}

export interface Workload {
  app: string;
  image: string;
  replicas: number;
  restart_policy: string;
  failover_priority: string;
  placement_preference: string;
  anti_affinity: boolean;
  ports: PortMapping[];
  env: string[];
  storage_mode: string;
  volumes: VolumeMount[];
  resources?: ResourceSpec;
  healthcheck?: HealthCheckSpec;
  node_selector?: Record<string, string>;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface PortMapping {
  host_port: number;
  container_port: number;
  host_addr: string;
  protocol: string;
}

export interface VolumeMount {
  host_path: string;
  container_path: string;
  mode: string;
}

export interface ResourceSpec {
  limits?: ResourceLimits;
  requests?: ResourceRequests;
}

export interface ResourceLimits {
  cpu?: string;
  memory?: string;
}

export interface ResourceRequests {
  cpu?: string;
  memory?: string;
}

export interface HealthCheckSpec {
  type: string;
  path?: string;
  port?: number;
  command?: string;
  interval?: string;
  timeout?: string;
  retries?: number;
  start_period?: string;
}

export interface Event {
  id: string;
  type: string;
  severity: string;
  source: string;
  message: string;
  metadata?: Record<string, string>;
  timestamp: string;
}

export interface ClusterStatus {
  version: string;
  node: Node | null;
  resources: NodeResources | null;
  workload_count: number;
  cluster_members: number;
  timestamp: string;
}
