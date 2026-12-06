<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLayout from '@/layouts/AppLayout.vue';
import type { SharedProps } from '@/types';

const user = computed(() => usePage<SharedProps>().props.auth.user);
</script>

<template>
    <AppLayout title="Dashboard">
        <section class="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
            <p class="text-zinc-600 dark:text-zinc-400">
                Welcome back, <span class="font-medium text-zinc-900 dark:text-zinc-100">{{ user?.name }}</span>.
            </p>
        </section>
    </AppLayout>
</template>
