import { Form } from '@inertiajs/react';

import BenchLayout from '@/layouts/BenchLayout';
import type { RunConfig, Scenario } from '@/types/benchmark';

interface Props {
    scenarios: Scenario[];
    preset: RunConfig;
}

export default function Create({ scenarios, preset }: Props) {
    return (
        <BenchLayout title="New benchmark">
            <Form action="/benchmarks" method="post" className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <fieldset className="flex flex-col gap-3">
                            <legend className="mb-2 text-sm font-medium text-zinc-700">Scenario</legend>
                            {scenarios.map((scenario, index) => (
                                <label
                                    key={scenario.key}
                                    className="flex cursor-pointer items-center gap-3 rounded-lg border border-zinc-200 bg-white px-4 py-3 has-checked:border-zinc-900"
                                >
                                    <input
                                        type="radio"
                                        name="scenario"
                                        value={scenario.key}
                                        defaultChecked={index === scenarios.length - 1}
                                    />
                                    <span className="font-medium">{scenario.label}</span>
                                    <code className="ml-auto text-xs text-zinc-500">
                                        {scenario.request.method} {scenario.request.path}
                                    </code>
                                </label>
                            ))}
                            {errors.scenario && <p className="text-sm text-red-600">{errors.scenario}</p>}
                        </fieldset>

                        <section className="rounded-lg border border-zinc-200 bg-white px-4 py-3 text-sm">
                            <p className="font-medium">Load profile: smoke</p>
                            <p className="text-zinc-600">
                                Starts at {preset.startRate} requests/s, then{' '}
                                {preset.stages
                                    .map((stage) => `${stage.target} requests/s over ${stage.duration}`)
                                    .join(', ')}
                                .
                            </p>
                        </section>

                        <button
                            type="submit"
                            disabled={processing}
                            className="self-start rounded-lg bg-zinc-900 px-5 py-2.5 font-medium text-white disabled:opacity-50"
                        >
                            {processing ? 'Starting...' : 'Run'}
                        </button>
                    </>
                )}
            </Form>
        </BenchLayout>
    );
}
