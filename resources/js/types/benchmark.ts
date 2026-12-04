export interface Stage {
    target: number;
    duration: string;
}

export interface RunConfig {
    startRate: number;
    stages: Stage[];
}

export interface Scenario {
    key: string;
    label: string;
    request: { method: string; path: string };
}

export type RunStatus = 'queued' | 'running' | 'done' | 'failed';

export interface BenchmarkRun {
    id: number;
    scenario: string;
    status: RunStatus;
    config: RunConfig;
    started_at: string | null;
    finished_at: string | null;
    error: string | null;
    total_requests: number | null;
    avg_rps: number | null;
    p50_ms: number | null;
    p95_ms: number | null;
    p99_ms: number | null;
    error_rate: number | null;
    dropped_iterations: number | null;
    laravel_version: string;
    k6_version: string | null;
    created_at: string;
}
