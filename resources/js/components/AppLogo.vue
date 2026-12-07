<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import type { SharedProps } from '@/types';

const site = computed(() => usePage<SharedProps>().props.site);
</script>

<template>
    <span class="inline-flex min-w-0 items-center gap-2.5 font-medium tracking-display">
        <template v-if="site.logo">
            <img
                :src="site.logo"
                alt=""
                class="h-7 w-auto max-w-32 shrink-0 object-contain"
                :class="{ 'dark:hidden': site.logo_dark }"
            />
            <img
                v-if="site.logo_dark"
                :src="site.logo_dark"
                alt=""
                class="hidden h-7 w-auto max-w-32 shrink-0 object-contain dark:block"
            />
        </template>
        <span v-else class="grid size-7 shrink-0 place-items-center rounded-pill bg-ink text-paper">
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
        <span class="truncate rail:sr-only">{{ site.name }}</span>
    </span>
</template>
