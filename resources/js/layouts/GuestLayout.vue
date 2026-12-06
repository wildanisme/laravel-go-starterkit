<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import type { SharedProps } from '@/types';

defineProps<{ title: string; description?: string }>();

const page = usePage<SharedProps>();
const status = computed(() => {
    const flashed = page.flash?.status;

    return typeof flashed === 'string' ? flashed : page.props.status;
});
</script>

<template>
    <div class="flex min-h-screen flex-col items-center justify-center px-4 py-12">
        <Link href="/" class="mb-8"><AppLogo /></Link>

        <main
            class="w-full max-w-sm rounded-xl border border-zinc-200 bg-white p-6 shadow-sm sm:p-8 dark:border-zinc-800 dark:bg-zinc-900"
        >
            <header class="mb-6 grid gap-1 text-center">
                <h1 class="text-xl font-semibold tracking-tight">{{ title }}</h1>
                <p v-if="description" class="text-sm text-zinc-500 dark:text-zinc-400">{{ description }}</p>
            </header>

            <div
                v-if="status"
                role="status"
                class="mb-4 rounded-md bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
            >
                {{ status }}
            </div>

            <slot />
        </main>

        <footer class="mt-6 text-center text-sm text-zinc-500 dark:text-zinc-400">
            <slot name="footer" />
        </footer>
    </div>
</template>
