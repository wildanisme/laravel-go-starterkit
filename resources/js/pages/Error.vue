<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import type { SharedProps } from '@/types';

const props = defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();

const copy: Record<number, { title: string; description: string }> = {
    403: { title: 'Access denied', description: 'You don’t have permission to view this page.' },
    404: { title: 'Page not found', description: 'The page you’re looking for doesn’t exist or was moved.' },
    419: { title: 'Page expired', description: 'Your session expired. Refresh the page and try again.' },
    429: { title: 'Too many requests', description: 'Slow down a little, then try again.' },
    500: { title: 'Something went wrong', description: 'An unexpected error occurred on our side. Please try again.' },
    503: { title: 'Down for maintenance', description: 'We’ll be back shortly.' },
};

const content = computed(
    () => copy[props.error.status] ?? { title: 'Error', description: props.error.message || 'Something went wrong.' },
);
function reload() {
    window.location.reload();
}

const signedIn = computed(() => Boolean(usePage<SharedProps>().props.auth?.user));
</script>

<template>
    <Head :title="content.title" />
    <div class="flex min-h-screen flex-col items-center justify-center px-6 text-center">
        <AppLogo class="mb-10" />
        <p class="font-mono text-sm text-zinc-500 dark:text-zinc-400">{{ error.status }}</p>
        <h1 class="mt-2 text-2xl font-semibold tracking-tight">{{ content.title }}</h1>
        <p class="mt-2 max-w-md text-sm text-zinc-600 dark:text-zinc-400">
            {{ error.status === 403 && error.message ? error.message : content.description }}
        </p>
        <div class="mt-8 flex gap-3 text-sm font-medium">
            <button
                v-if="error.status === 419"
                type="button"
                class="rounded-md bg-zinc-900 px-4 py-2 text-white hover:bg-zinc-700 dark:bg-white dark:text-zinc-900"
                @click="reload"
            >
                Refresh
            </button>
            <Link
                :href="signedIn ? admin('/dashboard') : '/'"
                class="rounded-md border border-zinc-300 px-4 py-2 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
            >
                {{ signedIn ? 'Back to dashboard' : 'Go home' }}
            </Link>
        </div>
    </div>
</template>
