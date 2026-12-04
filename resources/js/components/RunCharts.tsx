import { CartesianGrid, Line, LineChart, Tooltip, XAxis, YAxis } from 'recharts';
import type { TooltipContentProps } from 'recharts';

import type { BenchmarkPoint } from '@/types/benchmark';

// Categorical slots 1-3 of the reference palette, validated together for the white surface...
const series1 = '#257de0';
const series2 = '#f47230';
const series3 = '#00b894';

const ink = { primary: '#191919', secondary: '#666666', grid: '#e7e7e7', axis: '#c2c2c2' };

interface Series {
    key: keyof BenchmarkPoint;
    label: string;
    color: string;
}

interface ChartSpec {
    title: string;
    series: Series[];
    format: (value: number) => string;
    value?: (point: BenchmarkPoint, key: keyof BenchmarkPoint) => number;
    extra?: (point: BenchmarkPoint) => string;
}

const ms = (value: number) => `${value.toLocaleString(undefined, { maximumFractionDigits: 2 })} ms`;
const count = (value: number) => value.toLocaleString(undefined, { maximumFractionDigits: 0 });
const percent = (value: number) => `${value.toLocaleString(undefined, { maximumFractionDigits: 2 })}%`;

const charts: ChartSpec[] = [
    {
        title: 'Requests per second',
        series: [{ key: 'rps', label: 'Requests', color: series1 }],
        format: count,
        extra: (point) => `${point.vus} VUs`,
    },
    {
        title: 'Latency',
        series: [
            { key: 'p50_ms', label: 'p50', color: series1 },
            { key: 'p95_ms', label: 'p95', color: series2 },
            { key: 'p99_ms', label: 'p99', color: series3 },
        ],
        format: ms,
    },
    {
        title: 'Error rate',
        series: [{ key: 'error_rate', label: 'Errors', color: series1 }],
        format: percent,
        value: (point) => point.error_rate * 100,
    },
    {
        title: 'Dropped iterations',
        series: [{ key: 'dropped', label: 'Dropped', color: series1 }],
        format: count,
    },
];

export default function RunCharts({ points }: { points: BenchmarkPoint[] }) {
    return (
        <section className="flex flex-col gap-4">
            <div className="grid gap-4 md:grid-cols-2">
                {charts.map((chart) => (
                    <TimeSeriesChart key={chart.title} chart={chart} points={points} />
                ))}
            </div>
            <PointsTable points={points} />
        </section>
    );
}

function TimeSeriesChart({ chart, points }: { chart: ChartSpec; points: BenchmarkPoint[] }) {
    const data = points.map((point) => ({
        ...point,
        ...Object.fromEntries(
            chart.series.map((s) => [s.key, chart.value ? chart.value(point, s.key) : Number(point[s.key])]),
        ),
    }));

    return (
        <figure className="flex flex-col gap-2 rounded-lg border border-zinc-200 bg-white px-4 pt-3 pb-2">
            <figcaption className="flex items-center justify-between gap-3">
                <span className="text-sm font-medium" style={{ color: ink.primary }}>
                    {chart.title}
                </span>
                {chart.series.length > 1 && <Legend series={chart.series} />}
            </figcaption>
            <LineChart responsive data={data} style={{ width: '100%', height: 200 }} margin={{ top: 8, right: 8 }}>
                <CartesianGrid vertical={false} stroke={ink.grid} />
                <XAxis
                    dataKey="second"
                    tickFormatter={(second: number) => `${second}s`}
                    stroke={ink.axis}
                    tick={{ fill: ink.secondary, fontSize: 11 }}
                    tickLine={false}
                    minTickGap={24}
                />
                <YAxis
                    width={56}
                    tickFormatter={(value: number) => chart.format(value)}
                    axisLine={false}
                    tickLine={false}
                    tick={{ fill: ink.secondary, fontSize: 11 }}
                />
                <Tooltip
                    cursor={{ stroke: ink.axis, strokeWidth: 1 }}
                    content={(props) => <ChartTooltip {...props} chart={chart} />}
                    isAnimationActive={false}
                />
                {chart.series.map((s) => (
                    <Line
                        key={s.key}
                        dataKey={s.key}
                        name={s.label}
                        type="linear"
                        stroke={s.color}
                        strokeWidth={2}
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        dot={false}
                        activeDot={{ r: 4, stroke: '#ffffff', strokeWidth: 2 }}
                        isAnimationActive={false}
                    />
                ))}
            </LineChart>
        </figure>
    );
}

function Legend({ series }: { series: Series[] }) {
    return (
        <ul className="flex gap-3 text-xs" style={{ color: ink.secondary }}>
            {series.map((s) => (
                <li key={s.key} className="flex items-center gap-1.5">
                    <span className="inline-block h-0.5 w-3 rounded-full" style={{ backgroundColor: s.color }} />
                    {s.label}
                </li>
            ))}
        </ul>
    );
}

function ChartTooltip({ active, payload, chart }: TooltipContentProps & { chart: ChartSpec }) {
    const point = payload?.[0]?.payload as BenchmarkPoint | undefined;
    if (!active || !point) {
        return null;
    }

    return (
        <div className="rounded-md border border-zinc-200 bg-white px-3 py-2 text-xs shadow-sm">
            <p className="mb-1 font-medium" style={{ color: ink.primary }}>
                Second {point.second}
            </p>
            {payload.map((entry) => (
                <p key={String(entry.dataKey)} className="flex items-center gap-2" style={{ color: ink.secondary }}>
                    <span className="inline-block h-0.5 w-3 rounded-full" style={{ backgroundColor: entry.color }} />
                    {entry.name}
                    <span className="ml-auto pl-3 tabular-nums" style={{ color: ink.primary }}>
                        {chart.format(Number(entry.value))}
                    </span>
                </p>
            ))}
            {chart.extra && <p style={{ color: ink.secondary }}>{chart.extra(point)}</p>}
        </div>
    );
}

function PointsTable({ points }: { points: BenchmarkPoint[] }) {
    return (
        <details className="rounded-lg border border-zinc-200 bg-white px-4 py-3 text-sm">
            <summary className="cursor-pointer font-medium">Per-second data ({points.length} rows)</summary>
            <div className="mt-3 max-h-80 overflow-auto">
                <table className="w-full text-right tabular-nums">
                    <thead className="sticky top-0 bg-white text-xs text-zinc-500">
                        <tr>
                            <th className="py-1 text-left font-medium">Second</th>
                            <th className="font-medium">Requests</th>
                            <th className="font-medium">p50</th>
                            <th className="font-medium">p95</th>
                            <th className="font-medium">p99</th>
                            <th className="font-medium">Errors</th>
                            <th className="font-medium">Dropped</th>
                            <th className="font-medium">VUs</th>
                        </tr>
                    </thead>
                    <tbody>
                        {points.map((point) => (
                            <tr key={point.second} className="border-t border-zinc-100">
                                <td className="py-1 text-left">{point.second}s</td>
                                <td>{count(point.rps)}</td>
                                <td>{ms(point.p50_ms)}</td>
                                <td>{ms(point.p95_ms)}</td>
                                <td>{ms(point.p99_ms)}</td>
                                <td>{percent(point.error_rate * 100)}</td>
                                <td>{count(point.dropped)}</td>
                                <td>{count(point.vus)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </details>
    );
}
