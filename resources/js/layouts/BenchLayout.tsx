import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function BenchLayout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <header className="border-b border-zinc-200 bg-white">
                <div className="mx-auto flex max-w-3xl items-center justify-between px-6 py-4">
                    <Link href="/benchmarks/create" className="font-semibold">
                        Laravel Go Self-Benchmark
                    </Link>
                    <Link href="/benchmarks/create" className="text-sm text-zinc-600 hover:text-zinc-900">
                        New run
                    </Link>
                </div>
            </header>
            <main className="mx-auto flex max-w-3xl flex-col gap-6 px-6 py-8">
                <h1 className="text-2xl font-semibold">{title}</h1>
                {children}
            </main>
        </div>
    );
}
