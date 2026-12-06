<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import type { SharedProps } from '@/types';

const name = computed(() => usePage<SharedProps>().props.name);
</script>

<template>
    <span class="inline-flex items-center gap-2 font-semibold tracking-tight">
        <span class="grid size-8 place-items-center rounded-md bg-zinc-900 text-white dark:bg-white dark:text-zinc-900">
            <svg
                viewBox="0 0 24 24"
                class="size-4"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
                aria-hidden="true"
            >
                <path d="M5 4v16h14" stroke-linecap="round" stroke-linejoin="round" />
                <path d="M10 9h9" stroke-linecap="round" />
            </svg>
        </span>
        <span>{{ name }}</span>
    </span>
</template>
