// Runs one benchmark scenario. The app writes CONFIG and chooses the request,
// so the browser never controls the method, path, or body.
import http from 'k6/http';
import { check } from 'k6';

const cfg = JSON.parse(open(__ENV.CONFIG));

export const options = {
    discardResponseBodies: true,
    // The worker streams every sample with --out json=-; fewer tags keep each line short.
    systemTags: ['status'],
    summaryTrendStats: ['avg', 'p(50)', 'p(95)', 'p(99)'],
    scenarios: {
        bench: {
            executor: 'ramping-arrival-rate',
            startRate: cfg.startRate,
            timeUnit: '1s',
            preAllocatedVUs: cfg.preAllocatedVUs,
            maxVUs: cfg.maxVUs,
            stages: cfg.stages,
        },
    },
};

const params = {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: cfg.request.path },
};

export default function () {
    const { method, path, body } = cfg.request;
    const res = http.request(method, `${__ENV.TARGET_URL}${path}`, body ? JSON.stringify(body) : null, params);

    check(res, { 'status 2xx': (r) => r.status >= 200 && r.status < 300 });
}

// Prints one JSON line on stdout for the worker to read; k6 leaves out metrics that never fired...
export function handleSummary(data) {
    const value = (metric, stat) => data.metrics[metric]?.values?.[stat] ?? 0;

    const summary = {
        total_requests: value('http_reqs', 'count'),
        avg_rps: value('http_reqs', 'rate'),
        p50_ms: value('http_req_duration', 'p(50)'),
        p95_ms: value('http_req_duration', 'p(95)'),
        p99_ms: value('http_req_duration', 'p(99)'),
        error_rate: value('http_req_failed', 'rate'),
        dropped_iterations: value('dropped_iterations', 'count'),
    };

    return { stdout: JSON.stringify(summary) + '\n' };
}
