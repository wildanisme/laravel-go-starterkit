<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { LogOut } from 'lucide-vue-next';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import type { SharedProps } from '@/types';

defineProps<{ title: string }>();

const user = computed(() => usePage<SharedProps>().props.auth.user);
</script>

<template>
    <div class="min-h-screen">
        <header class="border-b border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
            <div class="mx-auto flex h-16 max-w-6xl items-center justify-between px-4">
                <Link href="/dashboard"><AppLogo /></Link>
                <div v-if="user" class="flex items-center gap-3 text-sm text-zinc-600 dark:text-zinc-400">
                    <span>{{ user.name }}</span>
                    <Link
                        href="/logout"
                        method="delete"
                        as="button"
                        class="inline-flex items-center gap-1 hover:text-zinc-900 dark:hover:text-zinc-100"
                    >
                        <LogOut class="size-4" aria-hidden="true" />
                        Log out
                    </Link>
                </div>
            </div>
        </header>

        <main class="mx-auto max-w-6xl px-4 py-8">
            <h1 class="mb-6 text-2xl font-semibold tracking-tight">{{ title }}</h1>
            <slot />
        </main>
    </div>
</template>
