<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import type { SharedProps } from '@/types';

// The site shows its logo when it has one, which usually carries its name
// already; otherwise its name, which falls back to APP_NAME on the server.
const site = computed(() => usePage<SharedProps>().props.site);
</script>

<template>
    <span class="flex max-w-full min-w-0 items-center gap-2.5 font-medium tracking-display">
        <template v-if="site.logo">
            <img
                :src="site.logo"
                :alt="site.name"
                class="h-8 w-auto max-w-full min-w-0 object-contain object-left rail:size-8 rail:object-cover"
                :class="{ 'dark:hidden': site.logo_dark }"
            />
            <img
                v-if="site.logo_dark"
                :src="site.logo_dark"
                :alt="site.name"
                class="hidden h-8 w-auto max-w-full min-w-0 object-contain object-left dark:block rail:size-8 rail:object-cover"
            />
        </template>
        <template v-else>
            <span class="grid size-7 shrink-0 place-items-center rounded-pill bg-ink text-paper">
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
            <span class="min-w-0 truncate rail:sr-only" :title="site.name">{{ site.name }}</span>
        </template>
    </span>
</template>
