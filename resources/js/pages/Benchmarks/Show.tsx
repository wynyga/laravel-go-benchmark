import { usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

import RunCharts from '@/components/RunCharts';
import BenchLayout from '@/layouts/BenchLayout';
import type { BenchmarkPoint, BenchmarkRun, RunStatus } from '@/types/benchmark';

interface Props {
    run: BenchmarkRun;
    points: BenchmarkPoint[];
}

const statusStyles: Record<RunStatus, string> = {
    queued: 'bg-zinc-100 text-zinc-700',
    running: 'bg-blue-100 text-blue-800',
    done: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800',
};

export default function Show({ run, points }: Props) {
    const active = run.status === 'queued' || run.status === 'running';
    const { start, stop } = usePoll(1000, { only: ['run', 'points'] }, { autoStart: false });

    useEffect(() => {
        if (!active) {
            return;
        }

        start();

        return stop;
    }, [active, start, stop]);

    return (
        <BenchLayout title={`Run #${run.id}`}>
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <span className={`rounded-full px-3 py-1 font-medium ${statusStyles[run.status]}`}>{run.status}</span>
                <span className="text-zinc-600">
                    Scenario <strong>{run.scenario}</strong>
                </span>
                <span className="text-zinc-500">
                    Laravel Go {run.laravel_version}
                    {run.k6_version && ` · k6 ${run.k6_version}`}
                </span>
            </div>

            {active && (
                <p className="text-sm text-zinc-600">
                    k6 is running against the target. This page updates every second.
                </p>
            )}

            {run.status === 'failed' && (
                <pre className="overflow-x-auto rounded-lg border border-red-200 bg-red-50 p-4 text-sm whitespace-pre-wrap text-red-800">
                    {run.error}
                </pre>
            )}

            {run.status === 'done' && (
                <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                    <Stat label="Requests" value={formatNumber(run.total_requests, 0)} />
                    <Stat label="Avg RPS" value={formatNumber(run.avg_rps, 1)} />
                    <Stat label="Error rate" value={`${formatNumber((run.error_rate ?? 0) * 100, 2)}%`} />
                    <Stat label="Dropped" value={formatNumber(run.dropped_iterations, 0)} />
                    <Stat label="p50" value={`${formatNumber(run.p50_ms, 2)} ms`} />
                    <Stat label="p95" value={`${formatNumber(run.p95_ms, 2)} ms`} />
                    <Stat label="p99" value={`${formatNumber(run.p99_ms, 2)} ms`} />
                </dl>
            )}

            {points.length > 0 && <RunCharts points={points} />}
        </BenchLayout>
    );
}

function Stat({ label, value }: { label: string; value: string }) {
    return (
        <div className="rounded-lg border border-zinc-200 bg-white px-4 py-3">
            <dt className="text-xs text-zinc-500">{label}</dt>
            <dd className="text-lg font-semibold tabular-nums">{value}</dd>
        </div>
    );
}

function formatNumber(value: number | null, digits: number): string {
    if (value === null) {
        return '–';
    }

    return value.toLocaleString(undefined, { minimumFractionDigits: digits, maximumFractionDigits: digits });
}
